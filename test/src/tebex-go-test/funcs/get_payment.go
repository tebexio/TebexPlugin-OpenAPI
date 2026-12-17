package funcs

import (
	"context"
)

func getPayment(ctx context.Context, client client, s *VarStore) error {
	txn, err := s.require("transactionId")
	if err != nil {
		return err
	}
	_, _, err = client.PaymentsAPI.GetPayment(ctx, txn).Execute()
	return err
}
