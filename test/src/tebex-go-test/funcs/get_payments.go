package funcs

import (
	"context"
)

func getPayments(ctx context.Context, client client, s *VarStore) error {
	_, _, err := client.PaymentsAPI.GetPayments(ctx).Limit(10).Execute()
	return err
}
