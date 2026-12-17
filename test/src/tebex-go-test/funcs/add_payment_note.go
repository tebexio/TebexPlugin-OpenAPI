package funcs

import (
	"context"
	TebexPlugin "github.com/tebexio/TebexPlugin"
)

func addPaymentNote(ctx context.Context, client client, s *VarStore) error {
	txn, err := s.require("transactionId")
	if err != nil {
		return err
	}
	_, err = client.PaymentsAPI.AddPaymentNote(ctx, txn).PaymentNoteRequest(TebexPlugin.PaymentNoteRequest{Note: "Plugin API test note"}).Execute()
	return err
}
