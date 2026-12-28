package main

import (
	"context"
	"os"
	"strconv"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type Repositorio interface {
	Salvar(e Requisicao) error
	Todos() ([]Evento, error)
	Ping() error // pergunta ao banco se ele está no ar
}

var repo Repositorio

// lerEnv lê uma variável de ambiente; se ela não existir, usa o valor padrão
func lerEnv(nome string, padrao string) string {
	valor := os.Getenv(nome)
	if valor == "" {
		return padrao
	}
	return valor
}

// nome da tabela: vem de TABLE_NAME (padrão "events")
var tabela = lerEnv("TABLE_NAME", "events")

type DynamoRepo struct {
	client *dynamodb.Client
}

func novoDynamoRepo() (Repositorio, error) {
	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion("us-east-1"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("test", "test", "")),
	)
	if err != nil {
		return nil, err
	}

	// endereço do banco: vem de DYNAMODB_ENDPOINT (padrão localhost)
	endpoint := lerEnv("DYNAMODB_ENDPOINT", "http://localhost:4566")
	client := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		o.BaseEndpoint = aws.String(endpoint)
	})
	return &DynamoRepo{client: client}, nil
}

// texto: etiqueta S
func texto(v string) types.AttributeValue {
	return &types.AttributeValueMemberS{Value: v}
}

// número: etiqueta N (o valor vai escrito como texto)
func numero(v float64) types.AttributeValue {
	return &types.AttributeValueMemberN{Value: strconv.FormatFloat(v, 'f', -1, 64)}
}

func (d *DynamoRepo) Salvar(e Requisicao) error {
	_, err := d.client.PutItem(context.Background(), &dynamodb.PutItemInput{
		TableName: aws.String("events"),
		Item: map[string]types.AttributeValue{
			"event_id":     texto(e.EventID),
			"developer_id": texto(e.DeveloperID),
			"tool":         texto(e.Tool),
			"quantity":     numero(e.Quantity),
			"cost_usd":     numero(e.CostUSD),
			"timestamp":    texto(e.Timestamp.UTC().Format("2006-01-02T15:04:05Z")),
		},
	})
	return err
}

type Evento struct {
	EventID     string  `json:"event_id" dynamodbav:"event_id"`
	DeveloperID string  `json:"developer_id" dynamodbav:"developer_id"`
	Tool        string  `json:"tool" dynamodbav:"tool"`
	Quantity    float64 `json:"quantity" dynamodbav:"quantity"`
	CostUSD     float64 `json:"cost_usd" dynamodbav:"cost_usd"`
	Timestamp   string  `json:"timestamp" dynamodbav:"timestamp"`
}

// Todos lê a tabela inteira
func (d *DynamoRepo) Todos() ([]Evento, error) {
	resposta, err := d.client.Scan(context.Background(), &dynamodb.ScanInput{
		TableName: aws.String("events"),
	})
	if err != nil {
		return nil, err
	}

	var eventos []Evento
	err = attributevalue.UnmarshalListOfMaps(resposta.Items, &eventos) // banco → Go
	return eventos, err
}

// Ping pergunta ao banco se a tabela existe (não lê os eventos)
func (d *DynamoRepo) Ping() error {
	_, err := d.client.DescribeTable(context.Background(), &dynamodb.DescribeTableInput{
		TableName: aws.String("events"),
	})
	return err
}
