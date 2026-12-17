package funcs

import (
	"context"
)

func setServerInformation(ctx context.Context, client client, s *VarStore) error {
	_, err := client.InformationAPI.SetServerInformation(ctx).RequestBody(map[string]interface{}{}).Execute()
	return err
}
