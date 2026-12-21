// Package sqlstore conserve les données dans une base relationnelle (ADR-006) : SQLite en
// développement et en démonstration, PostgreSQL au pilote, par le même code d'accès (GORM).
// Les ports du moteur (entries.Repository…) sont les seules portes d'entrée : GORM n'en sort pas.
package sqlstore

// merchantRow est la ligne d'une commerçante : un identifiant aléatoire, rien de personnel.
type merchantRow struct {
	ID        string `gorm:"primaryKey"`
	CreatedAt int64
}

func (merchantRow) TableName() string { return "merchants" }

// entryRow est la ligne d'une écriture du journal. Dates en nanosecondes UTC, 0 si non dite.
type entryRow struct {
	Seq          int64 `gorm:"primaryKey;autoIncrement"`
	ID           string
	MerchantID   string
	Kind         int
	Amount       int64
	Label        string
	SourceID     string
	Author       string
	OccurredOn   int64
	RecordedAt   int64
	Estimated    bool
	Payment      int
	Counterparty string
	Replaces     string
	Cancelled    bool
}

func (entryRow) TableName() string { return "entries" }

// settlementRow est la ligne d'un règlement de crédit.
type settlementRow struct {
	Seq        int64 `gorm:"primaryKey;autoIncrement"`
	ID         string
	MerchantID string
	EntryID    string
	Amount     int64
	OccurredOn int64
	RecordedAt int64
	Author     string
	SourceID   string
	Replaces   string
	Cancelled  bool
}

func (settlementRow) TableName() string { return "settlements" }

// eraseGuard autorise la suppression des lignes d'une commerçante, le temps de son effacement.
type eraseGuard struct {
	MerchantID string `gorm:"primaryKey"`
}

func (eraseGuard) TableName() string { return "erase_guard" }

// consentRow est une ligne d'accord (FR-018) : le dernier de la commerçante est l'actif.
type consentRow struct {
	Seq         int64 `gorm:"primaryKey;autoIncrement"`
	MerchantID  string
	GivenAt     int64
	TextVersion string
	MessageID   string
}

func (consentRow) TableName() string { return "consents" }

// profileRow est le profil d'une commerçante (FR-032).
type profileRow struct {
	MerchantID    string `gorm:"primaryKey"`
	DigestEnabled bool
	DigestHour    int
}

func (profileRow) TableName() string { return "profiles" }

// digestRow est le marqueur du bilan d'un jour (D5). Day est le début du jour, en nanosecondes UTC.
type digestRow struct {
	MerchantID string `gorm:"primaryKey"`
	Day        int64  `gorm:"primaryKey"`
	Status     string
	Attempts   int
	// ChangedAt : un champ UpdatedAt serait réécrit par GORM à chaque Update (voir chatRow).
	ChangedAt int64 `gorm:"column:updated_at"`
}

func (digestRow) TableName() string { return "daily_digests" }

// accountRow est le compte facultatif d'une commerçante (FR-037) : rien de lisible sur la personne.
type accountRow struct {
	MerchantID   string `gorm:"primaryKey"`
	PhoneCipher  []byte
	PhoneHash    string
	PasswordHash string
	Blocked      bool
	CreatedAt    int64
}

func (accountRow) TableName() string { return "accounts" }

// attemptRow est un essai de connexion ou de création, repéré par une empreinte.
type attemptRow struct {
	Seq int64 `gorm:"primaryKey;autoIncrement"`
	Key string
	At  int64
}

func (attemptRow) TableName() string { return "login_attempts" }

// chatRow est la ligne d'une conversation (FR-039).
type chatRow struct {
	MerchantID string `gorm:"primaryKey"`
	ID         string `gorm:"primaryKey"`
	Title      string
	Pinned     bool
	// ChangedAt (et non UpdatedAt) : GORM réécrirait lui-même un champ de ce nom à chaque Update, avec l'heure
	// courante en secondes, et la conversation sortirait de la liste.
	ChangedAt int64 `gorm:"column:updated_at"`
}

func (chatRow) TableName() string { return "chats" }

// chatLineRow est un échange d'une conversation.
type chatLineRow struct {
	Seq        int64 `gorm:"primaryKey;autoIncrement"`
	MerchantID string
	ChatID     string
	Author     string
	Text       string
	At         int64
}

func (chatLineRow) TableName() string { return "chat_lines" }

// aiProviderRow est un fournisseur d'IA (FR-042).
type aiProviderRow struct {
	ID           string `gorm:"primaryKey"`
	Name         string
	Type         string
	BaseURL      string
	APIKeyEnv    string
	ExternalData bool
	KeySealed    string `gorm:"column:api_key_sealed"` // clé chiffrée, jamais en clair (FR-042)
}

func (aiProviderRow) TableName() string { return "ai_providers" }

// aiProviderTypeRow est un modèle de fournisseur du formulaire (FR-042).
type aiProviderTypeRow struct {
	ID           string `gorm:"primaryKey"`
	Label        string
	BaseURL      string
	APIKeyEnv    string
	ExternalData bool
	Position     int
}

func (aiProviderTypeRow) TableName() string { return "ai_provider_types" }

// aiModelRow est un modèle d'un fournisseur ; TestedAt en nanosecondes, 0 sans test valide.
type aiModelRow struct {
	ID              string `gorm:"primaryKey"`
	ProviderID      string
	Name            string
	Kind            string
	ReasoningEffort string
	TestedAt        int64
	// TestedLatencyMs : vitesse du dernier test réussi.
	TestedLatencyMs int64
	// CreatedAt : sans cette balise, GORM remplirait seul un 0 avec l'heure en secondes, lue ensuite comme des
	// nanosecondes (1970) ; un modèle antérieur à la colonne doit garder 0.
	CreatedAt int64 `gorm:"autoCreateTime:false"`
}

func (aiModelRow) TableName() string { return "ai_models" }

// aiChainRow est un modèle dans la liste d'une action.
type aiChainRow struct {
	Action   string `gorm:"primaryKey"`
	Position int    `gorm:"primaryKey"`
	ModelID  string
}

func (aiChainRow) TableName() string { return "ai_action_models" }
