# QR Menu System 🍽️

Sistema di gestione menu digitali con codici QR per ristoranti. Semplice, solido, production-ready.

**Versione:** 3.0.0 Simplified  
**Stack:** Go 1.26 + MongoDB Atlas  
**Deploy:** Coolify  
**Status:** 🚧 Progetto personale non commerciale - Beta testing

---

## 📚 Documentazione

**📖 [Wiki Completa](https://github.com/gigliofr/qr-menu/wiki)** - Tutta la documentazione estesa è disponibile nella wiki:

- 🏗️ [Architettura del Sistema](https://github.com/gigliofr/qr-menu/wiki/Architettura-Sistema)  
- ⚖️ [Guida Compliance Legale Italiana](https://github.com/gigliofr/qr-menu/wiki/Guida-Compliance-Italiana)  
- 🏢 [Configurazione Progetto Non Commerciale](https://github.com/gigliofr/qr-menu/wiki/Configurazione-Non-Commerciale)  
- 🔒 [Modulo Security](https://github.com/gigliofr/qr-menu/wiki/Security-Module)  
- 🧪 [Testing Guide](https://github.com/gigliofr/qr-menu/wiki/Testing-Guide)  
- 🐛 [Troubleshooting](https://github.com/gigliofr/qr-menu/wiki/Troubleshooting-Menu-Visibili)  
- 🛡️ [Risoluzione Alert Sicurezza](https://github.com/gigliofr/qr-menu/wiki/Security-Alert-Resolution)  

---

## 🚀 Deploy su Coolify (Produzione)

### 1. Setup MongoDB Atlas

1. Crea account gratuito su [MongoDB Atlas](https://www.mongodb.com/cloud/atlas)
2. Crea cluster (free tier M0)
3. Vai a: **Security → Database Access → Add Database User**
4. Consigliato per Coolify: crea un utente con password
5. Se vuoi usare X.509, scarica il certificato PEM (include certificate + private key)

### 2. Setup Coolify

1. Crea un nuovo servizio dal repository GitHub.
2. Assicurati che Coolify rilevi il `Dockerfile` nella root del progetto.
3. Imposta le variabili d'ambiente minime:

```bash
MONGODB_URI=mongodb+srv://user:password@cluster0.XXXXX.mongodb.net/qr-menu?retryWrites=true&w=majority
MONGODB_DB_NAME=qr-menu
SESSION_SECRET=change_me_in_production_min_32_chars
ENVIRONMENT=production
LOG_LEVEL=info
PORT=8080
```

4. Se vuoi usare X.509, monta il certificato nel container e imposta `MONGODB_CERT_PATH` oppure `MONGODB_CERT_CONTENT`.

### 3. Deploy Automatico

Push su `main` → il webhook di GitHub avvia la build del `Dockerfile` su Coolify.
Il `HEALTHCHECK` del Dockerfile (`/api/v1/health`) fa passare il traffico al nuovo container solo quando risponde.

**URL Pubblico**: `https://qr-menu.geniuscrafters.it`

---

## 🏠 Sviluppo Locale

### Prerequisiti
- Go 1.26+
- MongoDB Atlas account
- Certificato X.509 (`.pem`) solo se usi autenticazione X.509

### Setup

```bash
# 1. Clone
git clone https://github.com/gigliofr/qr-menu.git
cd qr-menu

# 2. Configura variabili d'ambiente
$env:MONGODB_URI="mongodb+srv://..."
$env:MONGODB_DB_NAME="qr-menu"
$env:SESSION_SECRET="..."

# Solo se usi X.509
$env:MONGODB_CERT_PATH="C:\path\to\cert.pem"  # Per dev locale

# 3. Build & Run
go build -o qr-menu .
./qr-menu

# Oppure direttamente
go run main.go
```

**Server avviato**: `http://localhost:8080`

---

## 📡 API Endpoints

### Autenticazione
- `GET  /login` - Pagina login
- `POST /login` - Effettua login
- `GET  /register` - Pagina registrazione
- `POST /register` - Crea account
- `GET  /logout` - Logout

### Menu Management
- `GET  /admin` - Dashboard amministrativa
- `POST /api/v1/menu` - Crea menu
- `GET  /api/v1/menu` - Lista menu
- `GET  /api/v1/menu/{id}` - Dettagli menu
- `PUT  /api/v1/menu/{id}` - Aggiorna menu
- `DELETE /api/v1/menu/{id}` - Elimina menu

### Public
- `GET  /menu/{id}` - Visualizza menu pubblico (per clienti)
- `GET  /qr/{id}` - Scarica QR code del menu

### Monitoring
- `GET  /api/v1/health` - Health check
- `GET  /api/v1/metrics` - Metriche (autenticato)

---

## 🏗️ Architettura

```
qr-menu/
├── main.go              # Entry point
├── db/                  # MongoDB layer
│   ├── mongo.go         # Connection & CRUD
│   └── mongo_features.go
├── handlers/            # HTTP handlers
├── models/              # Data models
├── pkg/                 # Core packages
│   ├── app/             # App initialization
│   ├── cache/           # Response caching
│   ├── errors/          # Errori e circuit breaker
│   ├── http/            # Helper di risposta
│   ├── metrics/         # Metriche di business
│   └── middleware/      # HTTP middlewares
├── security/            # Security (rate limit, audit, GDPR)
├── analytics/           # Analytics & metrics
├── logger/              # Structured logging
├── templates/           # HTML templates
├── static/              # CSS, JS, images
└── web/                 # Frontend assets
```

**Database:** MongoDB Atlas (solo database, no file storage)  
**Auth:** X.509 certificate authentication  
**Session:** Cookie-based con Gorilla sessions  
**Caching:** In-memory response cache  

---

## 🔒 Sicurezza

- **Autenticazione X.509**: Certificate-based per MongoDB
- **Password Hashing**: bcrypt
- **Sessions**: Secure HTTP-only cookies
- **Rate Limiting**: Protezione contro brute-force
- **Audit Logging**: Tracking azioni utente
- **GDPR Compliance**: Data export/deletion
- **Security Headers**: HSTS, CSP, X-Frame-Options

---

## 🧪 Testing

```bash
# Run test esistenti
go test ./...

# Run test con coverage
go test -cover ./...

# Test specifici
go test ./pkg/cache/...
go test ./pkg/middleware/...
```

Il test di integrazione MongoDB (`mongodb_integration_test.go`) gira solo se è impostato
`MONGODB_TEST_URI`: crea un database `qrmenu_test_*` e lo cancella alla fine. Nel CI usa un
servizio `mongo:7`; in locale:

```powershell
docker run -d --rm --name qr-mongo-test -p 27098:27017 mongo:7
$env:MONGODB_TEST_URI="mongodb://localhost:27098"; go test -count=1 -run TestMongoDBConnection -v .
docker stop qr-mongo-test
```

Con un URI `mongodb://` senza `tls=true` la connessione è in chiaro (Mongo locale o di CI);
`mongodb+srv://` (Atlas), `tls=true` e X.509 usano sempre TLS.

**Test Coverage**: ~85% (core packages)

---

## 📊 Monitoring

### Coolify e Grafana
- Build e log del container: Coolify → qr-menu → Deployments / Logs
- Log storici: Grafana Cloud (Loki), `{job="qr-menu"}`
- Disponibilità: Uptime Kuma

### Health Check
```bash
curl https://qr-menu.geniuscrafters.it/api/v1/health
```

**Expected Response:**
```json
{
  "status": "ok",
  "mongodb": "connected",
  "uptime": "2h15m30s"
}
```

---

## 🐛 Troubleshooting

### Problema: `TLS internal error` MongoDB
**Causa**: Certificato X.509 incompleto o malformato  
**Fix**: Verifica che `MONGODB_CERT_CONTENT` includa ENTRAMBI:
- `-----BEGIN CERTIFICATE-----` ... `-----END CERTIFICATE-----`
- `-----BEGIN PRIVATE KEY-----` ... `-----END PRIVATE KEY-----`

### Problema: `pattern matches no files: templates/*.html`
**Causa**: Template non copiati in Docker build  
**Fix**: Verificato - Dockerfile ora copia correttamente `templates/`, `static/`, `web/`

### Problema: App crash al startup
**Causa**: MongoDB non configurato (ora obbligatorio)  
**Fix**: Configura tutte le variabili d'ambiente richieste

---

## 📝 License

MIT License - vedi [LICENSE](LICENSE) per dettagli

---

## 🤝 Contributing

Questo è un progetto semplificato per produzione. Feature enterprise (ML, PWA, notifications) sono state rimosse per mantenere il codice pulito e manutenibile.

Per modifiche:
1. Fork del repository
2. Crea feature branch
3. Commit con messaggi chiari
4. Push e crea Pull Request

---

## 📞 Support

**Issues**: [GitHub Issues](https://github.com/gigliofr/qr-menu/issues)  

---

**Built with ❤️ for restaurants**
