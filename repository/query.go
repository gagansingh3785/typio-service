package repository

const (
	GetParagraphsCountQuery = "SELECT COUNT(*) FROM paragraphs;"
	GetParagraphByIDQuery   = "SELECT id, uuid, content, created_at, updated_at FROM " +
		"(SELECT id, uuid, content, created_at, updated_at, ROW_NUMBER() OVER () AS row_num FROM paragraphs) " +
		"AS numbered WHERE row_num = :row_num;"

	InsertParagraphsQuery = "INSERT INTO paragraphs (content, created_at, updated_at) " +
		"VALUES (:content, :created_at, :updated_at) RETURNING id, uuid, content, created_at, updated_at;"

	CreateRoomQuery = "INSERT INTO rooms (capacity, active, players, host, created_at, updated_at) " +
		"VALUES (:capacity, :active, :players, :host, :created_at, :updated_at) RETURNING uuid, capacity, active, players, host, created_at, updated_at;"

	GetRoomByIDQuery = "SELECT uuid, capacity, active, players, host, created_at, updated_at FROM rooms WHERE uuid = :uuid;"

	UpdateRoomQuery = "UPDATE rooms SET capacity = :capacity, active = :active, players = :players, host = :host, updated_at = :updated_at WHERE uuid = :uuid " +
		"RETURNING uuid, capacity, active, players, host, created_at, updated_at;"

	DeleteRoomQuery = "DELETE FROM rooms WHERE uuid = :uuid;"
)
