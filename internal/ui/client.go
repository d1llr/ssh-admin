// internal/ui/ssh_service.go
package ui

import (
	"context"

	"ssh-admin/services/ssh"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type SSHService struct {
	ctx     context.Context
	backend *ssh.SSHService
}

func NewSSHService() *SSHService {
	return &SSHService{
		backend: ssh.NewSSHService(),
	}
}

func (s *SSHService) Startup(ctx context.Context) {
	s.ctx = ctx
}

func (s *SSHService) Connect(host, user, password string) error {
	src := ssh.SSHClientSource{
		Host:     host,
		User:     user,
		Password: password,
	}

	handler := func(data []byte) {
		// каждую порцию вывода шлём во фронт
		runtime.EventsEmit(s.ctx, "ssh-output", string(data))
	}

	return s.backend.Connect(src, handler)
}

func (s *SSHService) Send(cmd string) error {
	return s.backend.Send(cmd)
}

func (s *SSHService) Close() {
	s.backend.Close()
}
