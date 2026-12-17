package funcs

import (
	"context"
)

func getPaymentsPaged(ctx context.Context, client client, s *VarStore) error {
	_, _, err := client.PaymentsAPI.GetPaymentsPaged(ctx).Page(1).Simple(optString(s, "simple", "false")).Execute()
	return err
}
