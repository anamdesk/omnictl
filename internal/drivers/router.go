package drivers

// Device represents a connected client in the router network.
type Device struct {
	Domain   string
	IP       string
	MAC      string
	Port     string
	IpType   string
	DevType  string
	Status   string
	PortType string
	Time     string
	HostName string
	Alias    string
}

// BlockedEntry is one MAC filter row shown as blocked.
type BlockedEntry struct {
	Network string
	SSID    string
	MAC     string
	Name    string
}

// RouterInterface defines the clean contract for any router driver (Huawei, TP-Link, etc.).
type RouterInterface interface {
	Login() error
	GetStatus() error
	ListDevices(onlineOnly bool) ([]Device, error)
	ListBlocked() ([]BlockedEntry, error)
	BlockDevice(target string, force bool) error
	UnblockDevice(target string) error
	UnblockAll() error
	Restart(yes bool) error
}
