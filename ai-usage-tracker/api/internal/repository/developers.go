package repository

import (
	"context"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"sort"
)

// For this small local dataset. Use a dedicated directory for large deployments.
func (d *Dynamo) DeveloperIDs(ctx context.Context) ([]string, error) {
	pages := dynamodb.NewScanPaginator(d.client, &dynamodb.ScanInput{
		TableName: aws.String(d.table), ProjectionExpression: aws.String("developer_id"), ConsistentRead: aws.Bool(true),
	})
	seen := make(map[string]bool)
	ids := make([]string, 0)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, item := range page.Items {
			id, err := getS(item, "developer_id")
			if err != nil {
				return nil, err
			}
			if !seen[id] {
				ids = append(ids, id)
				seen[id] = true
			}
		}
	}
	sort.Strings(ids)
	return ids, nil
}
