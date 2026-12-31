package drivers

import (
	"fmt"
	"github.com/anamdesk/omnictl/internal/config"
)

// TPLinkDriver is a placeholder for future TP-Link router integration.
type TPLinkDriver struct {
	cfg config.RouterConfig
}

func NewTPLinkDriver(cfg config.RouterConfig) (*TPLinkDriver, error) {
	return &TPLinkDriver{cfg: cfg}, nil
}

func (t *TPLinkDriver) Login() error {
	return fmt.Errorf("TP-Link driver not implemented yet")
}

func (t *TPLinkDriver) GetStatus() error {
	return fmt.Errorf("TP-Link driver not implemented yet")
}

func (t *TPLinkDriver) ListDevices(onlineOnly bool) ([]Device, error) {
	return nil, fmt.Errorf("TP-Link driver not implemented yet")
}

func (t *TPLinkDriver) ListBlocked() ([]BlockedEntry, error) {
	return nil, fmt.Errorf("TP-Link driver not implemented yet")
}

func (t *TPLinkDriver) BlockDevice(target string, force bool) error {
	return fmt.Errorf("TP-Link driver not implemented yet")
}

func (t *TPLinkDriver) UnblockDevice(target string) error {
	return fmt.Errorf("TP-Link driver not implemented yet")
}

func (t *TPLinkDriver) UnblockAll() error {
	return fmt.Errorf("TP-Link driver not implemented yet")
}

func (t *TPLinkDriver) Restart(yes bool) error {
	return fmt.Errorf("TP-Link driver not implemented yet")
}
