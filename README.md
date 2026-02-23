# Texas Hold'em Poker Hand Evaluation System

A university assignment implementing Texas Hold'em poker hand evaluation, comparison, and Monte Carlo win probability calculation. The system consists of a Go backend REST API and a Flutter web frontend, containerized with Docker and deployable to Google Kubernetes Engine (GKE).

## Features

- **Hand Evaluation**: Evaluates the best 5-card hand from 2 hole cards + 5 community cards
- **Hand Comparison**: Compares two players' hands and determines the winner
- **Monte Carlo Probability**: Estimates win probability using configurable simulations

## Card Format

Cards use a 2-character string: **Suit + Rank**

- **Suits**: H (Hearts), S (Spades), C (Clubs), D (Diamonds)
- **Ranks**: 2-9, T (10), J, Q, K, A

Examples: `HA` = Ace of Hearts, `S7` = 7 of Spades, `CT` = 10 of Clubs

## Project Structure

```
Poker/
├── backend/           # Go REST API
│   ├── internal/
│   │   ├── api/       # HTTP handlers
│   │   └── poker/     # Core logic (cards, evaluator, comparator, montecarlo)
│   ├── main.go
│   ├── Dockerfile
│   └── go.mod
├── frontend/          # Flutter web app
│   ├── lib/
│   ├── Dockerfile
│   └── pubspec.yaml
├── kubernetes/        # GKE deployment manifests
│   ├── backend-deployment.yaml
│   └── frontend-deployment.yaml
└── README.md
```

## REST API Endpoints

### POST /evaluate

Evaluates the best hand from 2 hole cards and 5 community cards.

**Request:**
```json
{
  "hole_cards": ["HA", "SA"],
  "community_cards": ["HK", "SQ", "DJ", "CT", "C9"]
}
```

**Response:**
```json
{
  "best_hand": "Straight",
  "hand_value": 1234567,
  "best_cards": ["HA", "HK", "SQ", "DJ", "CT"]
}
```

### POST /compare

Compares two players' hands with the same community cards.

**Request:**
```json
{
  "player1_hole_cards": ["HA", "HK"],
  "player2_hole_cards": ["SA", "SK"],
  "community_cards": ["HQ", "HJ", "HT", "C9", "D2"]
}
```

**Response:**
```json
{
  "player1_hand": { "rank_name": "Straight", ... },
  "player2_hand": { "rank_name": "Three of a Kind", ... },
  "winner": "player1"
}
```

### POST /probability

Monte Carlo win probability estimation.

**Request:**
```json
{
  "hole_cards": ["HA", "HK"],
  "community_cards": [],
  "num_players": 2,
  "num_simulations": 10000
}
```

**Response:**
```json
{
  "win_probability": 0.67
}
```

## Local Development

### Backend

```bash
cd backend
go build -o poker-api .
./poker-api   # Listens on :8080
```

Run tests:
```bash
go test ./internal/poker/...
```

**Test verification:** See [docs/Hand_Comparison_Test_Results.md](docs/Hand_Comparison_Test_Results.md) for proof that hand evaluation and comparison match the professor-provided Excel test cases.

### Frontend

```bash
cd frontend
flutter pub get
flutter run -d chrome
```

For local testing with the backend, configure the API base URL to `http://localhost:8080` in `lib/screens/home_screen.dart`:

```dart
api = PokerApi(baseUrl: 'http://localhost:8080');
```

Then use `/evaluate`, `/compare`, `/probability` directly (no `/api` prefix).

## Docker Build

```bash
# Backend
cd backend
docker build -t poker-backend:latest .

# Frontend (requires Docker BuildKit for multi-stage with Flutter)
cd frontend
docker build -t poker-frontend:latest .
```

## Kubernetes Deployment (GKE)

**Prerequisites:**
- `gcloud` CLI configured
- `kubectl` configured for your GKE cluster
- GKE cluster with amd64 nodes

**Steps:**

1. Build images for amd64 (required for GKE):
   ```bash
   docker build -t poker-backend:latest ./backend
   docker build --platform linux/amd64 -t poker-frontend:latest ./frontend
   ```

2. Push to a container registry (e.g., GCR):
   ```bash
   docker tag poker-backend:latest gcr.io/YOUR_PROJECT/poker-backend:latest
   docker tag poker-frontend:latest gcr.io/YOUR_PROJECT/poker-frontend:latest
   docker push gcr.io/YOUR_PROJECT/poker-backend:latest
   docker push gcr.io/YOUR_PROJECT/poker-frontend:latest
   ```

3. Update `kubernetes/backend-deployment.yaml` and `kubernetes/frontend-deployment.yaml` to use your image URLs (e.g., `gcr.io/YOUR_PROJECT/poker-backend:latest`).

4. Deploy:
   ```bash
   kubectl apply -f kubernetes/
   ```

5. Get the frontend LoadBalancer external IP:
   ```bash
   kubectl get svc poker-frontend
   ```

6. Access the app at `http://<EXTERNAL-IP>`

The backend is not publicly exposed; the frontend nginx proxies `/api/*` to the backend ClusterIP service. Both deployments must be in the same namespace for the frontend to resolve `poker-backend`.

## Hand Rankings (Low to High)

1. High Card
2. Pair
3. Two Pair
4. Three of a Kind
5. Straight
6. Flush
7. Full House
8. Four of a Kind
9. Straight Flush

## Implementation Notes

- **From scratch**: No external poker libraries used; all evaluation logic is hand-implemented.
- **Monte Carlo**: Random deck shuffling with `math/rand`; each simulation deals random boards and opponent hands.
- **Card format**: Suit+Rank (e.g., `HA`, `S7`) per assignment specification.

## License

University assignment - not for production use.
