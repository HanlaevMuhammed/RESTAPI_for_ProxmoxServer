package providers

type AuthSession struct {
	Provider string
	Token    string
	Meta     map[string]string
}

type VM struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Node   string `json:"node"`
}

type VMProvider interface {
	Authenticate(username, password string) (*AuthSession, error)
	GetVMs(session *AuthSession) ([]VM, error)
	StartVM(session *AuthSession, vmID int) error
	StopVM(session *AuthSession, vmID int) error
	CreateVM(session *AuthSession, name string, ramGB, cpuCores int) (int, error)
	Health() error
}
