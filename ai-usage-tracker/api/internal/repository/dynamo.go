// Package repository isolates DynamoDB operations from business logic.
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ai-usage-tracker/api/internal/domain"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/shopspring/decimal"
)

type Dynamo struct {
	client *dynamodb.Client
	table string
}

func New(endpoint, region, table string) *Dynamo {
	// Explicit dummy credentials for LocalStack, never real AWS credentials.
	cfg := aws.Config{Region: region, Credentials: aws.CredentialsProviderFunc(func(context.Context)(aws.Credentials,error){
		return aws.Credentials{AccessKeyID:"test",SecretAccessKey:"test",Source:"localstack"},nil
	})}
	c := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options){ o.BaseEndpoint=aws.String(endpoint) })
	return &Dynamo{client:c,table:table}
}

func (d *Dynamo) Health(ctx context.Context) error {
	out, err := d.client.DescribeTable(ctx,&dynamodb.DescribeTableInput{TableName:aws.String(d.table)})
	if err != nil { return err }
	if out.Table == nil || out.Table.TableStatus != types.TableStatusActive { return errors.New("tabela ainda não está ativa") }
	return nil
}

// Init creates the table at startup. LocalStack healthcheck precedes the API,
// and the waiter prevents serving requests before the table is active.
func (d *Dynamo) Init(ctx context.Context) error {
	err:=d.Health(ctx)
	if err==nil {return nil}
	var missing *types.ResourceNotFoundException
	if errors.As(err,&missing) {
		_,err=d.client.CreateTable(ctx,&dynamodb.CreateTableInput{
			TableName:aws.String(d.table),
			AttributeDefinitions:[]types.AttributeDefinition{
				{AttributeName:aws.String("developer_id"),AttributeType:types.ScalarAttributeTypeS},
				{AttributeName:aws.String("event_key"),AttributeType:types.ScalarAttributeTypeS},
			},
			KeySchema:[]types.KeySchemaElement{
				{AttributeName:aws.String("developer_id"),KeyType:types.KeyTypeHash},
				{AttributeName:aws.String("event_key"),KeyType:types.KeyTypeRange},
			},
			BillingMode:types.BillingModePayPerRequest,
		})
		if err!=nil {
			var exists *types.ResourceInUseException
			if !errors.As(err,&exists) {return err}
		}
	} else {
		// Health might have found an existing table not yet ACTIVE.
		out,describeErr:=d.client.DescribeTable(ctx,&dynamodb.DescribeTableInput{TableName:aws.String(d.table)})
		if describeErr!=nil || out.Table==nil {return err}
	}
	return dynamodb.NewTableExistsWaiter(d.client).Wait(ctx,&dynamodb.DescribeTableInput{TableName:aws.String(d.table)},45*time.Second)
}

func s(v string) types.AttributeValue { return &types.AttributeValueMemberS{Value:v} }
func n(v decimal.Decimal) types.AttributeValue {return &types.AttributeValueMemberN{Value:v.String()}}

func (d *Dynamo) Put(ctx context.Context,e domain.Event) error {
	_,err:=d.client.PutItem(ctx,&dynamodb.PutItemInput{
		TableName:aws.String(d.table),
		Item:map[string]types.AttributeValue{
			"developer_id":s(e.DeveloperID),"event_key":s(e.SortKey()),"event_id":s(e.ID),
			"tool":s(e.Tool),"quantity":n(e.Quantity),"cost_usd":n(e.Cost),
			"timestamp":s(e.Timestamp.UTC().Format(time.RFC3339Nano)),
		},
	})
	return err
}

func getS(m map[string]types.AttributeValue,k string)(string,error){
	v,ok:=m[k].(*types.AttributeValueMemberS);if !ok{return "",fmt.Errorf("atributo inválido: %s",k)};return v.Value,nil
}
func getN(m map[string]types.AttributeValue,k string)(decimal.Decimal,error){
	v,ok:=m[k].(*types.AttributeValueMemberN);if !ok{return decimal.Zero,fmt.Errorf("atributo inválido: %s",k)};return decimal.NewFromString(v.Value)
}
func decode(m map[string]types.AttributeValue)(domain.Event,error){
	var e domain.Event
	var err error
	if e.ID,err=getS(m,"event_id");err!=nil{return e,err}
	if e.DeveloperID,err=getS(m,"developer_id");err!=nil{return e,err}
	if e.Tool,err=getS(m,"tool");err!=nil{return e,err}
	if e.Quantity,err=getN(m,"quantity");err!=nil{return e,err}
	if e.Cost,err=getN(m,"cost_usd");err!=nil{return e,err}
	ts,err:=getS(m,"timestamp");if err!=nil{return e,err}
	e.Timestamp,err=time.Parse(time.RFC3339Nano,ts)
	return e,err
}

// Query uses the partition key and optionally the UTC month prefix on the sort key.
// A positive limit bounds results; a zero limit exhausts all DynamoDB pages (monthly summary).
func (d *Dynamo) Query(ctx context.Context,developer,month string,limit int)([]domain.Event,error){
	input:=&dynamodb.QueryInput{
		TableName:aws.String(d.table),KeyConditionExpression:aws.String("#developer = :developer"),
		ExpressionAttributeNames:map[string]string{"#developer":"developer_id"},
		ExpressionAttributeValues:map[string]types.AttributeValue{":developer":s(developer)},
		ScanIndexForward:aws.Bool(false),ConsistentRead:aws.Bool(true),
	}
	if month!=""{
		input.KeyConditionExpression=aws.String("#developer = :developer AND begins_with(#key, :month)")
		input.ExpressionAttributeNames["#key"]="event_key"
		input.ExpressionAttributeValues[":month"]=s(month+"-")
	}
	events:=make([]domain.Event,0)
	for {
		if limit>0{input.Limit=aws.Int32(int32(limit-len(events)))}
		page,err:=d.client.Query(ctx,input);if err!=nil{return nil,err}
		for _,item:=range page.Items{
			e,err:=decode(item);if err!=nil{return nil,err}
			events=append(events,e)
		}
		if (limit>0 && len(events)>=limit)||len(page.LastEvaluatedKey)==0{break}
		input.ExclusiveStartKey=page.LastEvaluatedKey
	}
	return events,nil
}
