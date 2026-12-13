package db

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"qr-menu/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/gigliofr/gokit/mongox"
)

// MongoClient wrapper per MongoDB Atlas con autenticazione X.509
type MongoClient struct {
	client *mongo.Client
	DB     *mongo.Database // Reso pubblico per accesso diretto alle collection
	ctx    context.Context
	cancel context.CancelFunc
}

var (
	// Instance globale del client MongoDB
	MongoInstance *MongoClient
)

// Connect crea connessione a MongoDB Atlas.
func Connect() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Connection string MongoDB Atlas
	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		log.Println("⚠️  MONGODB_URI non configurato - uso storage JSON locale per sviluppo")
		MongoInstance = &MongoClient{}
		return nil
	}

	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12}
	if usesX509Auth(mongoURI) {
		certData, source, err := loadMongoClientCert()
		if err != nil {
			return err
		}

		cert, err := tls.X509KeyPair(certData, certData)
		if err != nil {
			return fmt.Errorf("errore nel parsing del certificato MongoDB da %s: %v", source, err)
		}

		tlsConfig.Certificates = []tls.Certificate{cert}
		log.Printf("✓ MongoDB X.509 abilitato usando certificato da %s", source)
	} else {
		log.Println("✓ MongoDB configurato con autenticazione standard, nessun certificato client richiesto")
	}

	// Opzioni di connessione: TLS solo dove serve (Atlas, tls=true, X.509),
	// così un Mongo locale o di CI senza TLS è raggiungibile.
	opts := options.Client().SetServerSelectionTimeout(5 * time.Second)
	if needsTLS(mongoURI) {
		opts.SetTLSConfig(tlsConfig)
	} else {
		log.Println("✓ MongoDB senza TLS (URI mongodb:// senza tls=true)")
	}

	// Connessione + ping sul primario (gokit/mongox chiude il client se il ping fallisce)
	client, err := mongox.Connect(ctx, mongoURI, mongox.WithAppName("qr-menu"), mongox.WithClientOptions(opts))
	if err != nil {
		return err
	}

	// Salva istanza
	ctx3, cancel3 := context.WithTimeout(context.Background(), 30*time.Second)

	dbName := os.Getenv("MONGODB_DB_NAME")
	if dbName == "" {
		dbName = "qr-menu"
	}

	MongoInstance = &MongoClient{
		client: client,
		DB:     client.Database(dbName),
		ctx:    ctx3,
		cancel: cancel3,
	}

	// Crea indici
	if err := MongoInstance.createIndexes(); err != nil {
		log.Printf("Avviso: errore nella creazione degli indici: %v", err)
	}

	log.Println("✓ Connesso a MongoDB Atlas")
	return nil
}

// needsTLS dice se la connessione va cifrata: sempre con mongodb+srv:// (Atlas)
// e con X.509, altrimenti solo se l'URI chiede tls=true o ssl=true.
func needsTLS(mongoURI string) bool {
	uri := strings.ToLower(mongoURI)
	if strings.HasPrefix(uri, "mongodb+srv://") || usesX509Auth(uri) {
		return true
	}
	_, query, _ := strings.Cut(uri, "?")
	for _, kv := range strings.Split(query, "&") {
		if kv == "tls=true" || kv == "ssl=true" {
			return true
		}
	}
	return false
}

func usesX509Auth(mongoURI string) bool {
	uri := strings.ToLower(mongoURI)
	return strings.Contains(uri, "authmechanism=mongodb-x509")
}

func loadMongoClientCert() ([]byte, string, error) {
	certContent := os.Getenv("MONGODB_CERT_CONTENT")
	if certContent != "" {
		certContent = strings.ReplaceAll(certContent, "\\n", "\n")
		return []byte(certContent), "MONGODB_CERT_CONTENT", nil
	}

	certPath := os.Getenv("MONGODB_CERT_PATH")
	if certPath == "" {
		return nil, "", fmt.Errorf("MONGODB_URI usa X.509 ma manca il certificato: imposta MONGODB_CERT_CONTENT o MONGODB_CERT_PATH")
	}

	certData, err := os.ReadFile(certPath)
	if err != nil {
		return nil, certPath, fmt.Errorf("errore lettura certificato da %s: %v", certPath, err)
	}

	return certData, certPath, nil
}

// Disconnect chiude la connessione
func (m *MongoClient) Disconnect() error {
	if m == nil || m.client == nil {
		return nil
	}

	// prima si annullava m.ctx e poi lo si passava a Disconnect, che falliva sempre
	m.cancel()
	mongox.Disconnect(m.client, 10*time.Second)

	log.Println("✓ Disconnesso da MongoDB")
	return nil
}

// GetDB restituisce il database MongoDB (per query dirette e debug)
func (m *MongoClient) GetDB() *mongo.Database {
	return m.DB
}

// ==================== RESTAURANTS ====================

// CreateRestaurant salva un ristorante
func (m *MongoClient) CreateRestaurant(ctx context.Context, restaurant *models.Restaurant) error {
	coll := m.DB.Collection("restaurants")
	_, err := coll.InsertOne(ctx, restaurant)
	if err != nil {
		return fmt.Errorf("errore insert restaurant: %v", err)
	}
	return nil
}

// GetRestaurantByID recupera un ristorante per ID
func (m *MongoClient) GetRestaurantByID(ctx context.Context, id string) (*models.Restaurant, error) {
	if m == nil || m.DB == nil {
		return loadRestaurantFromFile(id)
	}
	coll := m.DB.Collection("restaurants")
	var restaurant models.Restaurant
	err := coll.FindOne(ctx, bson.M{"_id": id}).Decode(&restaurant)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("errore find restaurant: %v", err)
	}
	return &restaurant, nil
}

// GetRestaurantByUsername recupera un ristorante per username
func (m *MongoClient) GetRestaurantByUsername(ctx context.Context, username string) (*models.Restaurant, error) {
	if m == nil || m.DB == nil {
		return loadRestaurantByField("username", username)
	}
	coll := m.DB.Collection("restaurants")
	var restaurant models.Restaurant
	err := coll.FindOne(ctx, bson.M{"username": username}).Decode(&restaurant)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("errore find restaurant by username: %v", err)
	}
	return &restaurant, nil
}

// GetRestaurantByEmail recupera un ristorante per email
func (m *MongoClient) GetRestaurantByEmail(ctx context.Context, email string) (*models.Restaurant, error) {
	if m == nil || m.DB == nil {
		return loadRestaurantByField("email", email)
	}
	coll := m.DB.Collection("restaurants")
	var restaurant models.Restaurant
	err := coll.FindOne(ctx, bson.M{"email": email}).Decode(&restaurant)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("errore find restaurant by email: %v", err)
	}
	return &restaurant, nil
}

// UpdateRestaurant aggiorna un ristorante
func (m *MongoClient) UpdateRestaurant(ctx context.Context, restaurant *models.Restaurant) error {
	coll := m.DB.Collection("restaurants")
	result := coll.FindOneAndUpdate(ctx,
		bson.M{"_id": restaurant.ID},
		bson.M{"$set": restaurant},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	)
	if result.Err() != nil && result.Err() != mongo.ErrNoDocuments {
		return fmt.Errorf("errore update restaurant: %v", result.Err())
	}
	return nil
}

// GetAllRestaurants recupera tutti i ristoranti
func (m *MongoClient) GetAllRestaurants(ctx context.Context) ([]*models.Restaurant, error) {
	if m == nil || m.DB == nil {
		return loadAllRestaurantsFromFiles()
	}
	coll := m.DB.Collection("restaurants")
	cursor, err := coll.Find(ctx, bson.M{})
	if err != nil {
		return nil, fmt.Errorf("errore find all restaurants: %v", err)
	}
	defer cursor.Close(ctx)

	var restaurants []*models.Restaurant
	if err = cursor.All(ctx, &restaurants); err != nil {
		return nil, fmt.Errorf("errore decode restaurants: %v", err)
	}
	return restaurants, nil
}

// ==================== USERS ====================

// CreateUser salva un nuovo utente
func (m *MongoClient) CreateUser(ctx context.Context, user *models.User) error {
	coll := m.DB.Collection("users")
	_, err := coll.InsertOne(ctx, user)
	if err != nil {
		return fmt.Errorf("errore insert user: %v", err)
	}
	return nil
}

// GetUserByID recupera un utente per ID
func (m *MongoClient) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	if m == nil || m.DB == nil {
		return nil, nil
	}
	coll := m.DB.Collection("users")
	var user models.User
	err := coll.FindOne(ctx, bson.M{"_id": id}).Decode(&user)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("errore find user: %v", err)
	}
	return &user, nil
}

// GetUserByUsername recupera un utente per username
func (m *MongoClient) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	if m == nil || m.DB == nil {
		return nil, nil
	}
	coll := m.DB.Collection("users")
	var user models.User
	err := coll.FindOne(ctx, bson.M{"username": username}).Decode(&user)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("errore find user by username: %v", err)
	}
	return &user, nil
}

// GetUserByEmail recupera un utente per email
func (m *MongoClient) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	if m == nil || m.DB == nil {
		return nil, nil
	}
	coll := m.DB.Collection("users")
	var user models.User
	err := coll.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("errore find user by email: %v", err)
	}
	return &user, nil
}

// GetRestaurantsByOwnerID recupera tutti i ristoranti di un utente
func (m *MongoClient) GetRestaurantsByOwnerID(ctx context.Context, ownerID string) ([]models.Restaurant, error) {
	if m == nil || m.DB == nil {
		return loadRestaurantsByOwnerFromFiles(ownerID)
	}
	coll := m.DB.Collection("restaurants")
	cursor, err := coll.Find(ctx, bson.M{"owner_id": ownerID, "is_active": true})
	if err != nil {
		return nil, fmt.Errorf("errore find restaurants by owner: %v", err)
	}
	defer cursor.Close(ctx)

	var restaurants []models.Restaurant
	if err := cursor.All(ctx, &restaurants); err != nil {
		return nil, fmt.Errorf("errore decode restaurants: %v", err)
	}
	return restaurants, nil
}

// UpdateUserLastLogin aggiorna il timestamp di ultimo login
func (m *MongoClient) UpdateUserLastLogin(ctx context.Context, userID string) error {
	coll := m.DB.Collection("users")
	_, err := coll.UpdateOne(
		ctx,
		bson.M{"_id": userID},
		bson.M{"$set": bson.M{"last_login": time.Now()}},
	)
	return err
}

// ==================== MENUS ====================

// CreateMenu salva un menu
func (m *MongoClient) CreateMenu(ctx context.Context, menu *models.Menu) error {
	coll := m.DB.Collection("menus")
	_, err := coll.InsertOne(ctx, menu)
	if err != nil {
		return fmt.Errorf("errore insert menu: %v", err)
	}
	return nil
}

// GetMenuByID recupera un menu per ID
func (m *MongoClient) GetMenuByID(ctx context.Context, id string) (*models.Menu, error) {
	if m == nil || m.DB == nil {
		return loadMenuFromFile(id)
	}
	coll := m.DB.Collection("menus")
	var menu models.Menu
	err := coll.FindOne(ctx, bson.M{"id": id}).Decode(&menu)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("errore find menu: %v", err)
	}
	return &menu, nil
}

// GetMenusByRestaurantID recupera tutti i menu di un ristorante
func (m *MongoClient) GetMenusByRestaurantID(ctx context.Context, restaurantID string) ([]*models.Menu, error) {
	if m == nil || m.DB == nil {
		return loadMenusByRestaurantFromFiles(restaurantID)
	}
	coll := m.DB.Collection("menus")

	// DEBUG: Log per capire cosa sta cercando
	log.Printf("🔍 GetMenusByRestaurantID - Cercando menu per restaurant_id: %s", restaurantID)

	cursor, err := coll.Find(ctx, bson.M{"restaurant_id": restaurantID})
	if err != nil {
		log.Printf("❌ Errore Find: %v", err)
		return nil, fmt.Errorf("errore find menus: %v", err)
	}
	defer cursor.Close(ctx)

	var menus []*models.Menu
	if err = cursor.All(ctx, &menus); err != nil {
		log.Printf("❌ Errore Decode: %v", err)
		return nil, fmt.Errorf("errore decode menus: %v", err)
	}

	log.Printf("✅ Trovati %d menu per restaurant_id: %s", len(menus), restaurantID)
	return menus, nil
}

// UpdateMenu aggiorna un menu
func (m *MongoClient) UpdateMenu(ctx context.Context, menu *models.Menu) error {
	coll := m.DB.Collection("menus")
	result := coll.FindOneAndUpdate(ctx,
		bson.M{"id": menu.ID},
		bson.M{"$set": menu},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	)
	if result.Err() != nil && result.Err() != mongo.ErrNoDocuments {
		return fmt.Errorf("errore update menu: %v", result.Err())
	}
	return nil
}

// UpdateManyMenus aggiorna più menu in una singola query (batch operation - risolve N+1)
func (m *MongoClient) UpdateManyMenus(ctx context.Context, filter bson.M, update bson.M) error {
	coll := m.DB.Collection("menus")
	result, err := coll.UpdateMany(ctx, filter, bson.M{"$set": update})
	if err != nil {
		return fmt.Errorf("errore update many menus: %v", err)
	}
	if result.MatchedCount == 0 {
		return nil // Nessun documento matchato (non è un errore)
	}
	return nil
}

// DeleteMenu elimina un menu
func (m *MongoClient) DeleteMenu(ctx context.Context, id string) error {
	coll := m.DB.Collection("menus")
	result, err := coll.DeleteOne(ctx, bson.M{"id": id})
	if err != nil {
		return fmt.Errorf("errore delete menu: %v", err)
	}
	if result.DeletedCount == 0 {
		return fmt.Errorf("menu non trovato")
	}
	return nil
}

// DeleteUser elimina un utente
func (m *MongoClient) DeleteUser(ctx context.Context, id string) error {
	coll := m.DB.Collection("users")
	result, err := coll.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return fmt.Errorf("errore delete user: %v", err)
	}
	if result.DeletedCount == 0 {
		return fmt.Errorf("user non trovato")
	}
	return nil
}

// DeleteRestaurant elimina un ristorante
func (m *MongoClient) DeleteRestaurant(ctx context.Context, id string) error {
	coll := m.DB.Collection("restaurants")
	result, err := coll.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return fmt.Errorf("errore delete restaurant: %v", err)
	}
	if result.DeletedCount == 0 {
		return fmt.Errorf("restaurant non trovato")
	}
	return nil
}

func loadRestaurantFromFile(id string) (*models.Restaurant, error) {
	data, err := os.ReadFile(filepath.Join("storage", "restaurant_"+id+".json"))
	if err != nil {
		return nil, nil
	}

	var restaurant models.Restaurant
	if err := json.Unmarshal(data, &restaurant); err != nil {
		return nil, fmt.Errorf("errore decode restaurant file: %v", err)
	}
	return &restaurant, nil
}

func loadRestaurantByField(field, value string) (*models.Restaurant, error) {
	restaurants, err := loadAllRestaurantsFromFiles()
	if err != nil {
		return nil, err
	}
	for _, restaurant := range restaurants {
		switch field {
		case "username":
			if restaurant.Username == value {
				return restaurant, nil
			}
		case "email":
			if strings.EqualFold(restaurant.Email, value) {
				return restaurant, nil
			}
		}
	}
	return nil, nil
}

func loadAllRestaurantsFromFiles() ([]*models.Restaurant, error) {
	files, err := filepath.Glob(filepath.Join("storage", "restaurant_*.json"))
	if err != nil {
		return nil, err
	}

	var restaurants []*models.Restaurant
	for _, filename := range files {
		data, err := os.ReadFile(filename)
		if err != nil {
			continue
		}

		var restaurant models.Restaurant
		if err := json.Unmarshal(data, &restaurant); err != nil {
			continue
		}
		restaurants = append(restaurants, &restaurant)
	}
	return restaurants, nil
}

func loadRestaurantsByOwnerFromFiles(ownerID string) ([]models.Restaurant, error) {
	restaurants, err := loadAllRestaurantsFromFiles()
	if err != nil {
		return nil, err
	}

	result := make([]models.Restaurant, 0, len(restaurants))
	for _, restaurant := range restaurants {
		if restaurant.OwnerID == ownerID && restaurant.IsActive {
			result = append(result, *restaurant)
		}
	}
	return result, nil
}

func loadMenuFromFile(id string) (*models.Menu, error) {
	data, err := os.ReadFile(filepath.Join("storage", "menu_"+id+".json"))
	if err != nil {
		return nil, nil
	}

	var menu models.Menu
	if err := json.Unmarshal(data, &menu); err != nil {
		return nil, fmt.Errorf("errore decode menu file: %v", err)
	}
	return &menu, nil
}

func loadMenusByRestaurantFromFiles(restaurantID string) ([]*models.Menu, error) {
	files, err := filepath.Glob(filepath.Join("storage", "menu_*.json"))
	if err != nil {
		return nil, err
	}

	var menus []*models.Menu
	for _, filename := range files {
		data, err := os.ReadFile(filename)
		if err != nil {
			continue
		}

		var menu models.Menu
		if err := json.Unmarshal(data, &menu); err != nil {
			continue
		}
		if menu.RestaurantID == restaurantID {
			menus = append(menus, &menu)
		}
	}
	return menus, nil
}

// GetAllMenus recupera tutti i menu
func (m *MongoClient) GetAllMenus(ctx context.Context) ([]*models.Menu, error) {
	coll := m.DB.Collection("menus")
	cursor, err := coll.Find(ctx, bson.M{})
	if err != nil {
		return nil, fmt.Errorf("errore find all menus: %v", err)
	}
	defer cursor.Close(ctx)

	var menus []*models.Menu
	if err = cursor.All(ctx, &menus); err != nil {
		return nil, fmt.Errorf("errore decode menus: %v", err)
	}
	return menus, nil
}

// ==================== SESSIONS ====================

// CreateSession salva una sessione
func (m *MongoClient) CreateSession(ctx context.Context, session *models.Session) error {
	coll := m.DB.Collection("sessions")
	_, err := coll.InsertOne(ctx, session)
	if err != nil {
		return fmt.Errorf("errore insert session: %v", err)
	}
	return nil
}

// GetSessionByID recupera una sessione per ID
func (m *MongoClient) GetSessionByID(ctx context.Context, id string) (*models.Session, error) {
	coll := m.DB.Collection("sessions")
	var session models.Session
	err := coll.FindOne(ctx, bson.M{"_id": id}).Decode(&session)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("errore find session: %v", err)
	}
	return &session, nil
}

// GetSessionsByRestaurantID recupera tutte le sessioni di un ristorante
func (m *MongoClient) GetSessionsByRestaurantID(ctx context.Context, restaurantID string) ([]*models.Session, error) {
	coll := m.DB.Collection("sessions")
	cursor, err := coll.Find(ctx, bson.M{
		"restaurant_id": restaurantID,
		"last_accessed": bson.M{
			"$gt": time.Now().Add(-24 * time.Hour),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("errore find sessions: %v", err)
	}
	defer cursor.Close(ctx)

	var sessions []*models.Session
	if err = cursor.All(ctx, &sessions); err != nil {
		return nil, fmt.Errorf("errore decode sessions: %v", err)
	}
	return sessions, nil
}

// UpdateSession aggiorna una sessione
func (m *MongoClient) UpdateSession(ctx context.Context, session *models.Session) error {
	coll := m.DB.Collection("sessions")
	result := coll.FindOneAndUpdate(ctx,
		bson.M{"_id": session.ID},
		bson.M{"$set": session},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	)
	if result.Err() != nil && result.Err() != mongo.ErrNoDocuments {
		return fmt.Errorf("errore update session: %v", result.Err())
	}
	return nil
}

// DeleteSession elimina una sessione
func (m *MongoClient) DeleteSession(ctx context.Context, id string) error {
	coll := m.DB.Collection("sessions")
	_, err := coll.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return fmt.Errorf("errore delete session: %v", err)
	}
	return nil
}

// DeleteExpiredSessions elimina sessioni scadute (>24h)
func (m *MongoClient) DeleteExpiredSessions(ctx context.Context) error {
	coll := m.DB.Collection("sessions")
	_, err := coll.DeleteMany(ctx, bson.M{
		"last_accessed": bson.M{
			"$lt": time.Now().Add(-24 * time.Hour),
		},
	})
	if err != nil {
		return fmt.Errorf("errore delete expired sessions: %v", err)
	}
	return nil
}

// ==================== UTILITY ====================

// createIndexes crea gli indici necessari
func (m *MongoClient) createIndexes() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Indici per restaurants
	restColl := m.DB.Collection("restaurants")
	restIndexModel := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "username", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "email", Value: 1}},
		},
	}
	if _, err := restColl.Indexes().CreateMany(ctx, restIndexModel); err != nil {
		return fmt.Errorf("errore creazione indici restaurants: %v", err)
	}

	// Indici per menus
	menuColl := m.DB.Collection("menus")
	menuIndexModel := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "restaurant_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "created_at", Value: -1}},
		},
	}
	if _, err := menuColl.Indexes().CreateMany(ctx, menuIndexModel); err != nil {
		return fmt.Errorf("errore creazione indici menus: %v", err)
	}

	// Indici per sessions
	sessionColl := m.DB.Collection("sessions")
	sessionIndexModel := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "restaurant_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "last_accessed", Value: -1}},
		},
		{
			Keys:    bson.D{{Key: "last_accessed", Value: 1}},
			Options: options.Index().SetExpireAfterSeconds(604800), // 7 giorni
		},
	}
	if _, err := sessionColl.Indexes().CreateMany(ctx, sessionIndexModel); err != nil {
		return fmt.Errorf("errore creazione indici sessions: %v", err)
	}

	// Indici per audit_logs
	auditColl := m.DB.Collection("audit_logs")
	auditIndexModel := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "restaurant_id", Value: 1}, {Key: "timestamp", Value: -1}},
		},
		{
			Keys: bson.D{{Key: "action", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "user_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "resource_type", Value: 1}},
		},
	}
	if _, err := auditColl.Indexes().CreateMany(ctx, auditIndexModel); err != nil {
		return fmt.Errorf("errore creazione indici audit_logs: %v", err)
	}

	// Indici per analytics_events
	analyticsColl := m.DB.Collection("analytics_events")
	analyticsIndexModel := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "restaurant_id", Value: 1}, {Key: "timestamp", Value: -1}},
		},
		{
			Keys: bson.D{{Key: "event_type", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "day_date", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "user_id", Value: 1}},
		},
	}
	if _, err := analyticsColl.Indexes().CreateMany(ctx, analyticsIndexModel); err != nil {
		return fmt.Errorf("errore creazione indici analytics_events: %v", err)
	}

	// ==================== INDICI MULTI-RISTORANTE ==================== ⭐

	// Indici per users (nuovo)
	usersColl := m.DB.Collection("users")
	usersIndexModel := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "username", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("idx_username"),
		},
		{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("idx_email"),
		},
		{
			Keys:    bson.D{{Key: "is_active", Value: 1}, {Key: "last_login", Value: -1}},
			Options: options.Index().SetName("idx_active_login"),
		},
		{
			Keys:    bson.D{{Key: "created_at", Value: -1}},
			Options: options.Index().SetName("idx_created_at"),
		},
	}
	if _, err := usersColl.Indexes().CreateMany(ctx, usersIndexModel); err != nil {
		return fmt.Errorf("errore creazione indici users: %v", err)
	}

	// Indici aggiuntivi per restaurants (owner_id)
	restaurantsColl := m.DB.Collection("restaurants")
	restaurantsNewIndexModel := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "owner_id", Value: 1}, {Key: "is_active", Value: 1}},
			Options: options.Index().SetName("idx_owner_active"),
		},
		{
			Keys:    bson.D{{Key: "owner_id", Value: 1}, {Key: "created_at", Value: -1}},
			Options: options.Index().SetName("idx_owner_created"),
		},
	}
	if _, err := restaurantsColl.Indexes().CreateMany(ctx, restaurantsNewIndexModel); err != nil {
		// Non è fatale se esistono già
		log.Printf("⚠️ Attenzione: alcuni indici restaurants potrebbero esistere già: %v", err)
	}

	// Indici per sessions (user_id + TTL)
	sessionsColl := m.DB.Collection("sessions")
	sessionsIndexModel := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "user_id", Value: 1}, {Key: "last_accessed", Value: -1}},
			Options: options.Index().SetName("idx_user_session"),
		},
		{
			Keys:    bson.D{{Key: "restaurant_id", Value: 1}},
			Options: options.Index().SetName("idx_restaurant_session"),
		},
		{
			Keys:    bson.D{{Key: "last_accessed", Value: 1}},
			Options: options.Index().SetExpireAfterSeconds(2592000).SetName("idx_session_ttl"), // 30 giorni
		},
	}
	if _, err := sessionsColl.Indexes().CreateMany(ctx, sessionsIndexModel); err != nil {
		log.Printf("⚠️ Attenzione: alcuni indici sessions potrebbero esistere già: %v", err)
	}

	log.Println("✅ Indici multi-ristorante creati con successo")

	return nil
}

// Ping verifica la connessione
func (m *MongoClient) Ping(ctx context.Context) error {
	return mongox.Ping(ctx, m.client)
}

// GetHealthStatus restituisce lo stato di salute di Mongo (o file-fallback)
func GetHealthStatus() map[string]interface{} {
	status := map[string]interface{}{
		"mongodb": "unknown",
		"mode":    "unknown",
	}

	if MongoInstance == nil {
		status["mongodb"] = "disabled"
		status["mode"] = "file-fallback"
		status["connected"] = false
		return status
	}

	if MongoInstance.client == nil || MongoInstance.DB == nil {
		status["mongodb"] = "not-configured"
		status["mode"] = "file-fallback"
		status["connected"] = false
		return status
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := MongoInstance.client.Ping(ctx, nil); err != nil {
		status["mongodb"] = "disconnected"
		status["mode"] = "mongodb"
		status["connected"] = false
		status["error"] = err.Error()
		return status
	}

	status["mongodb"] = "connected"
	status["mode"] = "mongodb"
	status["connected"] = true
	return status
}
