package setter

import "context"

type Deps struct {
	Permissions Permissions
	Records     Records
	InChat      func(ctx context.Context, threadID string)
}
