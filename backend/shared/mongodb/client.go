package mongodb

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDBClient struct {
	client   *mongo.Client
	database *mongo.Database
}

func NewMongoDBClient(uri, dbName string) (*MongoDBClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}

	// Verify connection
	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, err
	}

	return &MongoDBClient{
		client:   client,
		database: client.Database(dbName),
	}, nil
}

func (m *MongoDBClient) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return m.client.Disconnect(ctx)
}

func (m *MongoDBClient) GetCollection(collectionName string) *mongo.Collection {
	return m.database.Collection(collectionName)
}

func (m *MongoDBClient) GetDatabase() *mongo.Database {
	return m.database
}

func (m *MongoDBClient) InsertOne(collection string, document interface{}) (*mongo.InsertOneResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	coll := m.GetCollection(collection)
	return coll.InsertOne(ctx, document)
}

func (m *MongoDBClient) FindOne(collection string, filter interface{}, result interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	coll := m.GetCollection(collection)
	return coll.FindOne(ctx, filter).Decode(result)
}

func (m *MongoDBClient) UpdateOne(collection string, filter interface{}, update interface{}) (*mongo.UpdateResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	coll := m.GetCollection(collection)
	return coll.UpdateOne(ctx, filter, update)
}

func (m *MongoDBClient) DeleteOne(collection string, filter interface{}) (*mongo.DeleteResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	coll := m.GetCollection(collection)
	return coll.DeleteOne(ctx, filter)
}

func (m *MongoDBClient) Find(collection string, filter interface{}) (*mongo.Cursor, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	coll := m.GetCollection(collection)
	return coll.Find(ctx, filter)
}

// Connect creates a new MongoDB connection and returns the database
func Connect(uri, dbName string) (*mongo.Database, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}

	// Verify connection
	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, err
	}

	return client.Database(dbName), nil
}
