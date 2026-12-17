package funcs

import (
	"context"
)

func getPaymentFields(ctx context.Context, client client, s *VarStore) error {
	packageId, err := int64Var(s, "packageId")
	if err != nil {
		return err
	}
	_, _, err = client.PaymentsAPI.GetPaymentFields(ctx, packageId).Execute()
	return err
}
