package db

import "testing"

func TestNeedsTLS(t *testing.T) {
	cases := map[string]bool{
		"mongodb+srv://u:p@cluster0.example.mongodb.net/qr-menu?retryWrites=true":                     true,
		"mongodb+srv://cluster0.example.mongodb.net/?authSource=$external&authMechanism=MONGODB-X509": true,
		"mongodb://localhost:27017":                              false,
		"mongodb://mongo:27017/qr-menu?retryWrites=true":         false,
		"mongodb://db.example.com:27017/?tls=true":               true,
		"mongodb://db.example.com:27017/?replicaSet=rs&ssl=true": true,
		"mongodb://db.example.com:27017/?tls=false":              false,
		"mongodb://h:27017/?authMechanism=MONGODB-X509":          true,
	}
	for uri, want := range cases {
		if got := needsTLS(uri); got != want {
			t.Errorf("needsTLS(%q) = %v, want %v", uri, got, want)
		}
	}
}
