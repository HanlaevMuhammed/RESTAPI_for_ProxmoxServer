package clients

import (
	"Service/internal/providers"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type ProxmoxClient struct {
	baseURL    string
	httpClient *http.Client
}

func New(baseURL string) *ProxmoxClient {
	return &ProxmoxClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: true, //тестово игнорим ssl ошибки, нужен сертификат не забудь попросить
				}, //плюс почитать как встраивать для прода
			},
			Timeout: 20 * time.Second,
		},
	}
}

type AuthResponse struct {
	Data struct {
		Ticket              string `json:"ticket"`
		CSRFPreventionToken string `json:"CSRFPreventionToken"` //защита от CSRF атак
		Username            string `json:"username"`
	} `json:"data"`
	Errors map[string]interface{} `json:"errors,omitempty"`
}

func (c *ProxmoxClient) Authenticate(username, password string) (*providers.AuthSession, error) {
	authUsername := username
	if !strings.Contains(username, "@") {
		authUsername += "@freeipa"
	}

	authURL := fmt.Sprintf("https://%s/api2/json/access/ticket", c.baseURL)

	data := url.Values{}
	data.Set("username", authUsername)
	data.Set("password", password)

	resp, err := c.httpClient.PostForm(authURL, data)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var authResp AuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		return nil, err
	}

	if authResp.Data.Ticket == "" {
		return nil, fmt.Errorf("empty proxmox ticket")
	}

	return &providers.AuthSession{Provider: "proxmox", Token: authResp.Data.Ticket, Meta: map[string]string{
		"csrf": authResp.Data.CSRFPreventionToken}}, nil
}

func (c *ProxmoxClient) GetVMs(session *providers.AuthSession) ([]providers.VM, error) {
	url := fmt.Sprintf("https://%s/api2/json/nodes", c.baseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Cookie", fmt.Sprintf("PVEAuthCookie=%s", session.Token))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Proxmox returned status %d", resp.StatusCode)
	}

	var data struct {
		Data []struct {
			Node string `json:"node"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	var vms []providers.VM

	for _, n := range data.Data {
		vmURL := fmt.Sprintf("https://%s/api2/json/nodes/%s/qemu", c.baseURL, n.Node)
		vmReq, _ := http.NewRequest("GET", vmURL, nil)
		vmReq.Header.Set("Cookie", fmt.Sprintf("PVEAuthCookie=%s", session.Token))

		vmResp, err := c.httpClient.Do(vmReq)
		if err != nil {
			continue
		}
		defer vmResp.Body.Close()

		var vmData struct {
			Data []struct {
				VMID   int    `json:"vmid"`
				Name   string `json:"name"`
				Status string `json:"status"`
			} `json:"data"`
		}

		if err := json.NewDecoder(vmResp.Body).Decode(&vmData); err != nil {
			continue
		}

		for _, v := range vmData.Data {
			vms = append(vms, providers.VM{
				ID:     v.VMID,
				Name:   v.Name,
				Status: v.Status,
				Node:   n.Node,
			})
		}
	}

	return vms, nil
}

func (c *ProxmoxClient) getNodeForVM(session *providers.AuthSession, vmID int) (string, error) {
	vms, err := c.GetVMs(session)
	if err != nil {
		return "", fmt.Errorf("failed to fetch VMs: %w", err)
	}

	for _, vm := range vms {
		if vm.ID == vmID {
			return vm.Node, nil
		}
	}

	return "", fmt.Errorf("VM %d not found", vmID)
}

func (c *ProxmoxClient) StartVM(session *providers.AuthSession, vmID int) error {
	node, ok := session.Meta["node"]
	if !ok || node == "" {
		// динамически определяем ноду
		var err error
		node, err = c.getNodeForVM(session, vmID)
		if err != nil {
			return fmt.Errorf("cannot determine node for VM %d: %w", vmID, err)
		}
	}

	startURL := fmt.Sprintf("https://%s/api2/json/nodes/%s/qemu/%d/status/start", c.baseURL, node, vmID)
	req, err := http.NewRequest("POST", startURL, nil)
	if err != nil {
		return err
	}

	req.Header.Set("Cookie", fmt.Sprintf("PVEAuthCookie=%s", session.Token))
	req.Header.Set("CSRFPreventionToken", session.Meta["csrf"])

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Proxmox returned status %d", resp.StatusCode)
	}

	return nil
}

func (c *ProxmoxClient) StopVM(session *providers.AuthSession, vmID int) error {
	node, ok := session.Meta["node"]
	if !ok || node == "" {
		// динамически определяем ноду
		var err error
		node, err = c.getNodeForVM(session, vmID)
		if err != nil {
			return fmt.Errorf("cannot determine node for VM %d: %w", vmID, err)
		}
	}

	stopURL := fmt.Sprintf("https://%s/api2/json/nodes/%s/qemu/%d/status/stop", c.baseURL, node, vmID)
	req, err := http.NewRequest("POST", stopURL, nil)
	if err != nil {
		return err
	}

	req.Header.Set("Cookie", fmt.Sprintf("PVEAuthCookie=%s", session.Token))
	req.Header.Set("CSRFPreventionToken", session.Meta["csrf"])

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Proxmox returned status %d", resp.StatusCode)
	}

	return nil
}

func (c *ProxmoxClient) CreateVM(session *providers.AuthSession, name string, ramGB, cpuCores int) (int, error) {
	node := session.Meta["node"]
	if node == "" {
		node = "pve01" // default node, можно потом динамически брать
	}

	createURL := fmt.Sprintf("https://%s/api2/json/nodes/%s/qemu", c.baseURL, node)

	data := url.Values{}
	data.Set("vmid", "0") // 0 — Proxmox сам выдаст ID
	data.Set("name", name)
	data.Set("memory", fmt.Sprintf("%d", ramGB*1024)) // RAM в MB
	data.Set("cores", fmt.Sprintf("%d", cpuCores))
	data.Set("net0", "virtio,bridge=vmbr0")              // базовая сеть
	data.Set("ide2", "local:iso/debian.iso,media=cdrom") // ISO для установки, можно убрать

	req, err := http.NewRequest("POST", createURL, strings.NewReader(data.Encode()))
	if err != nil {
		return 0, err
	}

	req.Header.Set("Cookie", fmt.Sprintf("PVEAuthCookie=%s", session.Token))
	req.Header.Set("CSRFPreventionToken", session.Meta["csrf"])
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("failed to create VM, status: %d", resp.StatusCode)
	}

	var respData struct {
		Data int `json:"data"` // Proxmox возвращает VMID
	}

	if err := json.NewDecoder(resp.Body).Decode(&respData); err != nil {
		return 0, err
	}

	return respData.Data, nil
}

func (c *ProxmoxClient) CheckConnection() error {
	url := fmt.Sprintf("https://%s/api2/json/version", c.baseURL)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return fmt.Errorf("Invalid connection for Proxmox: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("Proxmox return status: %d", resp.StatusCode)
	}

	return nil
}

func (c *ProxmoxClient) Health() error {
	return c.CheckConnection()
}
