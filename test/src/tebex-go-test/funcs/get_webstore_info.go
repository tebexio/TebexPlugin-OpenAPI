package funcs

import (
	"context"
)

func getWebstoreInfo(ctx context.Context, client client, s *VarStore) error {
	_, _, err := client.InformationAPI.GetWebstoreInfo(ctx).Execute()
	return err
}
