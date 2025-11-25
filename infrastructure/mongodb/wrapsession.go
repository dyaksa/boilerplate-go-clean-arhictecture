package mongodb

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

type WrapperSession struct {
	db *mongo.Database
}

func NewWrapper(db *mongo.Database) *WrapperSession {
	return &WrapperSession{db: db}
}

func (w *WrapperSession) WrapSession(ctx context.Context, fn func(ctx context.Context) error) error {
	sess, err := w.db.Client().StartSession()
	if err != nil {
		return err
	}

	defer sess.EndSession(ctx)

	err = mongo.WithSession(ctx, sess, func(ctx context.Context) error {
		if err := sess.StartTransaction(); err != nil {
			return err
		}

		err = fn(ctx)

		switch {
		case errors.Is(err, mongo.ErrNoDocuments):
			_ = sess.AbortTransaction(ctx)
			return fmt.Errorf("document not found")
		case err != nil:
			_ = sess.AbortTransaction(ctx)
			return err
		}

		return sess.CommitTransaction(ctx)
	})

	return err
}
