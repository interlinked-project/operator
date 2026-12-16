// Package operator connects the takeover to the shared blocks: the operators
// are those the cms lists, and they say they are here in storage.
package operator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"github.com/interlinked-project/cms/modules/service/cms"
	"github.com/interlinked-project/storage/modules/service/storage"
)

// Operators is the part of the cms ledger that lists them.
type Operators interface {
	Operators(ctx context.Context) ([]cms.Appointment, error)
}

// Roster is the cms's operators, in the order they were appointed.
type Roster struct{ Ledger Operators }

// Operators returns their addresses.
func (r Roster) Operators(ctx context.Context) ([]string, error) {
	list, err := r.Ledger.Operators(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(list))
	for i, a := range list {
		out[i] = a.Operator
	}
	return out, nil
}

// Records is the part of storage that keeps records.
type Records interface {
	Records(ctx context.Context, name string) ([]storage.Record, error)
	PutRecord(ctx context.Context, name string, file storage.Record) error
}

// Beats keeps each operator's count in a record of its own, which only the
// storage's writers can change. The record holds no data: its revision is
// the count.
type Beats struct{ Storage Records }

// name is what storage takes: 64 hexadecimal characters.
func name(who string) string {
	sum := sha256.Sum256([]byte("operator-here/" + who))
	return hex.EncodeToString(sum[:])
}

// Count is the newest revision of the operator's record.
func (b Beats) Count(ctx context.Context, who string) (int64, error) {
	found, err := b.Storage.Records(ctx, name(who))
	if len(found) == 0 {
		return 0, err
	}
	return int64(found[0].Rev), nil // newest first
}

// Beat writes the next revision.
func (b Beats) Beat(ctx context.Context, me string) error {
	count, err := b.Count(ctx, me)
	if err != nil && count == 0 {
		return errors.Join(errors.New("could not read our count"), err)
	}
	next := storage.Record{Rev: int(count) + 1}
	return b.Storage.PutRecord(ctx, name(me), next)
}
