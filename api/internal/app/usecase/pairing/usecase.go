package pairing

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	repoclient "github.com/char2cs/crowbar/api/internal/app/repository/client"
	codepkg "github.com/char2cs/crowbar/api/internal/app/usecase/pairing/internal/code"
	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing/internal/offer"
	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

type usecase struct {
	reader   ClientReader
	writer   ClientWriter
	computer func(context.Context) string
	slot     codepkg.Slot
}

func New(
	reader ClientReader,
	writer ClientWriter,
	computer func(context.Context) string,
) (
	codes Codes,
	clients Clients,
) {
	u := &usecase{reader: reader, writer: writer, computer: computer}
	return u, u
}

func (u *usecase) Mint(
	now time.Time,
) (
	code string,
	err error,
) {
	code, err = codepkg.Generate()
	if err != nil {
		return "", err
	}
	u.slot.Issue(code, now.Add(CodeTTL))
	return code, nil
}

func (u *usecase) Describe(
	ctx context.Context,
	code string,
	digest string,
	addresses []string,
) (
	name string,
	link string,
	picture []string,
	err error,
) {
	name = u.computer(ctx)
	link, picture, err = offer.Compose(name, code, digest, addresses)
	if err != nil {
		return "", "", nil, fmt.Errorf("pairing: %w", err)
	}
	return name, link, picture, nil
}

func (u *usecase) Redeem(
	ctx context.Context,
	request Request,
	now time.Time,
) (
	token string,
	c domainclient.Client,
	computer string,
	err error,
) {
	claimedCode, claimedExpiry, err := u.slot.Claim(request.Code, now)
	if err != nil {
		return "", domainclient.Client{}, "", err
	}

	token, c, err = u.admit(ctx, request, now)
	if err != nil {
		u.slot.Restore(claimedCode, claimedExpiry)
		return "", domainclient.Client{}, "", err
	}
	return token, c, u.computer(ctx), nil
}

func (u *usecase) admit(
	ctx context.Context,
	request Request,
	now time.Time,
) (
	token string,
	c domainclient.Client,
	err error,
) {
	replaces, err := u.holderOf(ctx, request.Held)
	if err != nil {
		return "", domainclient.Client{}, err
	}
	token, err = newToken()
	if err != nil {
		return "", domainclient.Client{}, err
	}
	c = domainclient.Client{
		ID:        uuid.NewString(),
		TokenHash: domainclient.HashToken(token),
		Name:      request.Name,
		PairedAt:  now,
		LastSeen:  now,
		Replaces:  replaces,
	}
	if err = u.writer.Save(ctx, c); err != nil {
		return "", domainclient.Client{}, fmt.Errorf("pairing: persist client: %w", err)
	}
	return token, c, nil
}

func (u *usecase) holderOf(
	ctx context.Context,
	token string,
) (
	id string,
	err error,
) {
	if token == "" {
		return "", nil
	}
	clients, err := u.List(ctx)
	if err != nil {
		return "", err
	}
	hash := domainclient.HashToken(token)
	for _, client := range clients {
		if client.Admits(hash) {
			return client.ID, nil
		}
	}
	return "", nil
}

func (u *usecase) List(
	ctx context.Context,
) (
	clients []domainclient.Client,
	err error,
) {
	clients, err = u.reader.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("pairing: list clients: %w", err)
	}
	return clients, nil
}

func (u *usecase) Revoke(
	ctx context.Context,
	id string,
	at time.Time,
) error {
	err := u.writer.Revoke(ctx, id, at)
	if errors.Is(err, repoclient.ErrNotFound) {
		return ErrClientNotFound
	}
	if err != nil {
		return fmt.Errorf("pairing: revoke client: %w", err)
	}
	return nil
}

const tokenBytes = 32

func newToken() (
	token string,
	err error,
) {
	buf := make([]byte, tokenBytes)
	if _, err = rand.Read(buf); err != nil {
		return "", fmt.Errorf("pairing: token entropy: %w", err)
	}
	return hex.EncodeToString(buf), nil
}
