package mongodb

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

type Database interface {
	Collection(name string) Collection
	Session(ctx context.Context, fn func(sessCtx context.Context) error) error
}

type Collection interface {
	FindOne(ctx context.Context, filter interface{}, opts ...options.Lister[options.FindOneOptions]) SingleResult
	InsertOne(ctx context.Context, document interface{}, opts ...options.Lister[options.InsertOneOptions]) (interface{}, error)
	InsertMany(ctx context.Context, documents []interface{}, opts ...options.Lister[options.InsertManyOptions]) (interface{}, error)
	DeleteOne(ctx context.Context, filter interface{}, opts ...options.Lister[options.DeleteOneOptions]) (int64, error)
	Find(ctx context.Context, filter interface{}, opts ...options.Lister[options.FindOptions]) (Cursor, error)
	CountDocuments(ctx context.Context, filter interface{}, opts ...options.Lister[options.CountOptions]) (int64, error)
	Aggregate(ctx context.Context, pipeline interface{}, opts ...options.Lister[options.AggregateOptions]) (Cursor, error)
	UpdateOne(ctx context.Context, filter interface{}, update interface{}, opts ...options.Lister[options.UpdateOneOptions]) (*mongo.UpdateResult, error)
	UpdateMany(ctx context.Context, filter interface{}, update interface{}, opts ...options.Lister[options.UpdateManyOptions]) (*mongo.UpdateResult, error)
}

type SingleResult interface {
	Decode(interface{}) error
}

type Cursor interface {
	Close(ctx context.Context) error
	Next(ctx context.Context) bool
	Decode(val interface{}) error
	All(ctx context.Context, results interface{}) error
}

type Client interface {
	Database(name string) Database
	Disconnect(ctx context.Context) error
	Ping(ctx context.Context) error
}

type client struct {
	cl *mongo.Client
}

type database struct {
	db   *mongo.Database
	wrap WrapperSession
}

type collection struct {
	coll *mongo.Collection
}

type mongoCursor struct {
	cur *mongo.Cursor
}

type mongoSingleResult struct {
	sr *mongo.SingleResult
}

func NewClient(uri string) (Client, error) {
	time.Local = time.UTC
	c, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}

	return &client{cl: c}, nil
}

func (m *client) Database(name string) Database {
	db := m.cl.Database(name)
	return &database{
		db:   db,
		wrap: *NewWrapper(db),
	}
}

func (d *database) Session(ctx context.Context, fn func(sessCtx context.Context) error) error {
	return d.wrap.WrapSession(ctx, fn)
}

func (d *database) Collection(name string) Collection {
	return &collection{
		coll: d.db.Collection(name),
	}
}

func (m *client) Ping(ctx context.Context) error {
	return m.cl.Ping(ctx, readpref.Primary())
}

func (m *client) Disconnect(ctx context.Context) error {
	return m.cl.Disconnect(ctx)
}

func (m *collection) FindOne(ctx context.Context, filter interface{}, opts ...options.Lister[options.FindOneOptions]) SingleResult {
	singleResult := m.coll.FindOne(ctx, filter, opts...)
	return &mongoSingleResult{sr: singleResult}
}

func (m *collection) Aggregate(ctx context.Context, pipeline interface{}, opts ...options.Lister[options.AggregateOptions]) (Cursor, error) {
	aggregateResult, err := m.coll.Aggregate(ctx, pipeline, opts...)
	return &mongoCursor{cur: aggregateResult}, err
}

func (m *collection) CountDocuments(ctx context.Context, filter interface{}, opts ...options.Lister[options.CountOptions]) (int64, error) {
	return m.coll.CountDocuments(ctx, filter, opts...)
}

func (m *collection) DeleteOne(ctx context.Context, filter interface{}, opts ...options.Lister[options.DeleteOneOptions]) (int64, error) {
	count, err := m.coll.DeleteOne(ctx, filter, opts...)
	return count.DeletedCount, err
}

func (m *collection) Find(ctx context.Context, filter interface{}, opts ...options.Lister[options.FindOptions]) (Cursor, error) {
	cursor, err := m.coll.Find(ctx, filter)
	return &mongoCursor{cur: cursor}, err
}

func (m *collection) InsertMany(ctx context.Context, documents []interface{}, opts ...options.Lister[options.InsertManyOptions]) (interface{}, error) {
	result, err := m.coll.InsertMany(ctx, documents, opts...)
	return result.InsertedIDs, err
}

func (m *collection) InsertOne(ctx context.Context, document interface{}, opts ...options.Lister[options.InsertOneOptions]) (interface{}, error) {
	result, err := m.coll.InsertOne(ctx, document, opts...)
	return result.InsertedID, err
}

func (m *collection) UpdateMany(ctx context.Context, filter interface{}, update interface{}, opts ...options.Lister[options.UpdateManyOptions]) (*mongo.UpdateResult, error) {
	return m.coll.UpdateMany(ctx, filter, update)
}

func (m *collection) UpdateOne(ctx context.Context, filter interface{}, update interface{}, opts ...options.Lister[options.UpdateOneOptions]) (*mongo.UpdateResult, error) {
	return m.coll.UpdateOne(ctx, filter, update)
}

func (m *mongoCursor) All(ctx context.Context, results interface{}) error {
	return m.cur.All(ctx, results)
}

func (m *mongoCursor) Close(ctx context.Context) error {
	return m.cur.Close(ctx)
}

func (m *mongoCursor) Decode(val interface{}) error {
	return m.cur.Decode(val)
}

func (m *mongoCursor) Next(ctx context.Context) bool {
	return m.cur.Next(ctx)
}

func (m *mongoSingleResult) Decode(v interface{}) error {
	return m.sr.Decode(v)
}
