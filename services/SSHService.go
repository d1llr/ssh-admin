package services

import (
	"fmt"
	"io"
	"log"
	"net"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
)

type SSHClientSource struct {
	Host     string
	User     string
	Password string
}

type SSHService struct {
	mu       sync.Mutex
	session  *SSHSession
	OnOutput func(data []byte)
}

func NewSSHService() *SSHService {
	return &SSHService{}
}

type OutputHandler func(data []byte)

type SSHSession struct {
	client  *ssh.Client
	session *ssh.Session

	stdin  io.WriteCloser
	stdout io.Reader
	stderr io.Reader

	mu   sync.Mutex
	open bool
}

func (s *SSHService) Pipes() (io.WriteCloser, io.Reader, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.session == nil || !s.session.open {
		return nil, nil, fmt.Errorf("no active session")
	}
	return s.session.stdin, s.session.stdout, nil
}

func newSSHSession(addr string, cfg *ssh.ClientConfig) (*SSHSession, error) {
	client, err := ssh.Dial("tcp", addr, cfg)
	if err != nil {
		return nil, fmt.Errorf("dial ssh: %w", err)
	}

	sess, err := client.NewSession()
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("new session: %w", err)
	}

	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}

	// 1) Запрашиваем PTY
	if err := sess.RequestPty("xterm-256color", 40, 120, modes); err != nil {
		sess.Close()
		client.Close()
		return nil, fmt.Errorf("RequestPty err: %w", err)
	}

	// 2) Пайпы нужно брать ДО Shell()
	stdin, err := sess.StdinPipe()
	if err != nil {
		sess.Close()
		client.Close()
		return nil, fmt.Errorf("stdin pipe: %w", err)
	}

	stdout, err := sess.StdoutPipe()
	if err != nil {
		sess.Close()
		client.Close()
		return nil, fmt.Errorf("stdout pipe: %w", err)
	}

	stderr, err := sess.StderrPipe()
	if err != nil {
		sess.Close()
		client.Close()
		return nil, fmt.Errorf("stderr pipe: %w", err)
	}

	// 3) ОДИН вызов Shell()
	if err := sess.Shell(); err != nil {
		sess.Close()
		client.Close()
		return nil, fmt.Errorf("start shell: %w", err)
	}

	log.Println("SSH shell started successfully")

	return &SSHSession{
		client:  client,
		session: sess,
		stdin:   stdin,
		stdout:  stdout,
		stderr:  stderr,
		open:    true,
	}, nil
}

func (s *SSHService) Connect(src SSHClientSource) error {
	log.Printf("client: %+v", src)

	config := &ssh.ClientConfig{
		User: src.User,
		Auth: []ssh.AuthMethod{
			ssh.Password(src.Password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}

	addr := net.JoinHostPort(src.Host, "22")

	session, err := newSSHSession(addr, config)
	if err != nil {
		return err
	}

	s.mu.Lock()
	// закрываем предыдущую сессию, если была
	if s.session != nil {
		s.session.Close()
	}
	s.session = session
	s.mu.Unlock()
	// запускаем чтение вывода
	//go session.RunOutputLoop(handler)

	return nil
}

func (s *SSHService) Send(data string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	log.Printf("send data: %+v", data)
	if s.session != nil {
		log.Printf("session alive!")
	}
	if s.session == nil {
		return fmt.Errorf("no active session")
	}
	return s.session.Send(data)

}

func (s *SSHService) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.session != nil {
		s.session.Close()
		s.session = nil
	}
}

func (s *SSHSession) Send(data string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.open {
		return fmt.Errorf("session closed")
	}
	_, err := io.WriteString(s.stdin, data)

	return err
}

func (s *SSHSession) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.open {
		return
	}
	s.open = false
	_ = s.session.Close()
	_ = s.client.Close()
}

func (s *SSHSession) RunOutputLoop(handler OutputHandler) {
	if s == nil {
		log.Println("RunOutputLoop: session is nil")
		return
	}
	if handler == nil {
		log.Println("RunOutputLoop: handler is nil")
		return
	}
	if s.stdout == nil && s.stderr == nil {
		log.Println("RunOutputLoop: stdout and stderr are nil")
		return
	}

	reader := io.MultiReader(s.stdout, s.stderr)
	buf := make([]byte, 4096)

	for {
		n, err := reader.Read(buf)
		if n > 0 {
			chunk := make([]byte, n)
			copy(chunk, buf[:n])
			handler(chunk)
		}
		if err != nil {
			break
		}
	}
}
