package operator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"github.com/interlinked-project/storage/modules/service/storage"
)

// Places keeps where each operator can be reached (a web address) in a
// record of its own, which only the storage's writers can change. Anyone who
// reads the storage can find the operator; no list is kept by one server.
type Places struct{ Storage Records }

// placeName is what storage takes: 64 hexadecimal characters.
func placeName(who string) string {
	sum := sha256.Sum256([]byte("operator-at/" + who))
	return hex.EncodeToString(sum[:])
}

// Address is where the operator said it can be reached. It is empty when the
// operator never said, or took it back.
func (p Places) Address(ctx context.Context, who string) (string, error) {
	found, err := p.Storage.Records(ctx, placeName(who))
	if len(found) == 0 {
		return "", err
	}
	newest := found[0] // newest first
	if newest.Deleted {
		return "", err
	}
	return string(newest.Data), err
}

// Announce says where we can be reached, as the next revision of our record.
func (p Places) Announce(ctx context.Context, me, address string) error {
	found, err := p.Storage.Records(ctx, placeName(me))
	if err != nil && len(found) == 0 {
		return errors.Join(errors.New("could not read our place"), err)
	}
	rev := 0
	if len(found) > 0 {
		rev = found[0].Rev
	}
	return p.Storage.PutRecord(ctx, placeName(me), storage.Record{
		Rev: rev + 1, Data: []byte(address),
	})
}

// Withdraw takes the address back, so that no one is sent to us.
func (p Places) Withdraw(ctx context.Context, me string) error {
	found, err := p.Storage.Records(ctx, placeName(me))
	if err != nil && len(found) == 0 {
		return errors.Join(errors.New("could not read our place"), err)
	}
	if len(found) == 0 {
		return nil
	}
	return p.Storage.PutRecord(ctx, placeName(me), storage.Record{
		Rev: found[0].Rev + 1, Deleted: true,
	})
}
