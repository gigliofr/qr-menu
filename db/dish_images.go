package db

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// DishImage è la foto di un piatto, già ridotta. Sta in MongoDB e non su disco
// perché il filesystem del container si azzera a ogni deploy.
type DishImage struct {
	ID           string    `bson:"_id"`
	RestaurantID string    `bson:"restaurant_id"`
	ContentType  string    `bson:"content_type"`
	Data         []byte    `bson:"data"`
	CreatedAt    time.Time `bson:"created_at"`
}

// URL è il valore salvato in MenuItem.ImageURL (senza "/" iniziale).
func (i *DishImage) URL() string { return DishImageURLPrefix + i.ID }

// DishImageURLPrefix è il percorso pubblico delle foto.
const DishImageURLPrefix = "images/dishes/"

// SaveDishImage salva una foto.
func (m *MongoClient) SaveDishImage(ctx context.Context, img *DishImage) error {
	_, err := m.DB.Collection("dish_images").InsertOne(ctx, img)
	return err
}

// GetDishImage restituisce nil, nil se la foto non esiste.
func (m *MongoClient) GetDishImage(ctx context.Context, id string) (*DishImage, error) {
	if m == nil || m.DB == nil {
		return nil, nil
	}
	var img DishImage
	err := m.DB.Collection("dish_images").FindOne(ctx, bson.M{"_id": id}).Decode(&img)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &img, nil
}

// DeleteDishImageIfUnused elimina la foto se nessun menu del ristorante la usa
// più: i piatti e i menu duplicati condividono la stessa foto.
func (m *MongoClient) DeleteDishImageIfUnused(ctx context.Context, restaurantID, imageURL string) error {
	if len(imageURL) <= len(DishImageURLPrefix) || imageURL[:len(DishImageURLPrefix)] != DishImageURLPrefix {
		return nil
	}
	n, err := m.DB.Collection("menus").CountDocuments(ctx, bson.M{
		"restaurant_id":              restaurantID,
		"categories.items.image_url": imageURL,
	})
	if err != nil || n > 0 {
		return err
	}
	_, err = m.DB.Collection("dish_images").DeleteOne(ctx, bson.M{
		"_id":           imageURL[len(DishImageURLPrefix):],
		"restaurant_id": restaurantID,
	})
	return err
}
