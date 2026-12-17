package funcs

import (
	"context"
	TebexPlugin "github.com/tebexio/TebexPlugin"
)

func updatePayment(ctx context.Context, client client, s *VarStore) error {
	txn, err := s.require("transactionId")
	if err != nil {
		return err
	}
	body := TebexPlugin.UpdatePaymentRequest{}
	body.SetUsername(optString(s, "username", "TebexDev"))
	body.SetStatus(optString(s, "paymentStatus", "complete"))
	_, err = client.PaymentsAPI.UpdatePayment(ctx, txn).UpdatePaymentRequest(body).Execute()
	return err
}
