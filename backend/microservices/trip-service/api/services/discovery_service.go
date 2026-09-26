package services

import (
	"context"
	"errors"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"solo-travellers-backend/microservices/trip-service/api/models"
	"solo-travellers-backend/shared/mongodb"
)

// Daily budget thresholds (USD) separating the budget, mid-range and luxury filters.
const (
	budgetMaxDaily = 70
	midMaxDaily    = 130
)

type DiscoveryService struct {
	destinations *mongo.Collection
	places       *mongo.Collection
}

func NewDiscoveryService(db *mongodb.MongoDBClient) *DiscoveryService {
	return &DiscoveryService{
		destinations: db.GetCollection("destinations"),
		places:       db.GetCollection("places"),
	}
}

// ListDestinations returns all destinations, popular ones first.
func (s *DiscoveryService) ListDestinations(ctx context.Context) ([]models.Destination, error) {
	return s.findDestinations(ctx, bson.M{})
}

// SearchDestinations filters destinations by name/country text and by
// category, budget and region. Empty fields are ignored.
func (s *DiscoveryService) SearchDestinations(ctx context.Context, req models.DestinationSearchRequest) ([]models.Destination, error) {
	filter := bson.M{}

	if req.Query != "" {
		q := bson.M{"$regex": regexp.QuoteMeta(req.Query), "$options": "i"}
		filter["$or"] = []bson.M{{"name": q}, {"country": q}}
	}
	if req.Filters.Category != "" {
		filter["categories"] = bson.M{"$regex": "^" + regexp.QuoteMeta(req.Filters.Category) + "$", "$options": "i"}
	}
	if req.Filters.Region != "" {
		filter["region"] = req.Filters.Region
	}
	switch req.Filters.Budget {
	case "":
	case "budget":
		filter["daily_budget"] = bson.M{"$lte": budgetMaxDaily}
	case "mid":
		filter["daily_budget"] = bson.M{"$gt": budgetMaxDaily, "$lte": midMaxDaily}
	case "luxury":
		filter["daily_budget"] = bson.M{"$gt": midMaxDaily}
	default:
		return nil, errors.New("invalid budget filter")
	}

	return s.findDestinations(ctx, filter)
}

func (s *DiscoveryService) findDestinations(ctx context.Context, filter bson.M) ([]models.Destination, error) {
	opts := options.Find().SetSort(bson.D{{Key: "popular", Value: -1}, {Key: "rating", Value: -1}})
	cursor, err := s.destinations.Find(ctx, filter, opts)
	if err != nil {
		return nil, errors.New("failed to retrieve destinations")
	}
	defer cursor.Close(ctx)

	destinations := []models.Destination{} // never nil, so the JSON is [] rather than null
	if err := cursor.All(ctx, &destinations); err != nil {
		return nil, errors.New("failed to decode destinations")
	}
	return destinations, nil
}

// PlacesByCity returns the places of interest in a city (case-insensitive).
func (s *DiscoveryService) PlacesByCity(ctx context.Context, city string) ([]models.Place, error) {
	filter := bson.M{"location.city": bson.M{"$regex": "^" + regexp.QuoteMeta(city) + "$", "$options": "i"}}
	opts := options.Find().SetSort(bson.D{{Key: "rating", Value: -1}})

	cursor, err := s.places.Find(ctx, filter, opts)
	if err != nil {
		return nil, errors.New("failed to retrieve places")
	}
	defer cursor.Close(ctx)

	places := []models.Place{}
	if err := cursor.All(ctx, &places); err != nil {
		return nil, errors.New("failed to decode places")
	}
	return places, nil
}

// SeedIfEmpty loads the starter destinations and places into empty collections.
func (s *DiscoveryService) SeedIfEmpty(ctx context.Context) error {
	now := time.Now()

	if n, err := s.destinations.CountDocuments(ctx, bson.M{}); err != nil {
		return err
	} else if n == 0 {
		docs := make([]interface{}, len(seedDestinations))
		for i, d := range seedDestinations {
			d.CreatedAt = now
			docs[i] = d
		}
		if _, err := s.destinations.InsertMany(ctx, docs); err != nil {
			return err
		}
	}

	if n, err := s.places.CountDocuments(ctx, bson.M{}); err != nil {
		return err
	} else if n == 0 {
		docs := make([]interface{}, len(seedPlaces))
		for i, p := range seedPlaces {
			p.CreatedAt = now
			docs[i] = p
		}
		if _, err := s.places.InsertMany(ctx, docs); err != nil {
			return err
		}
	}

	return nil
}
