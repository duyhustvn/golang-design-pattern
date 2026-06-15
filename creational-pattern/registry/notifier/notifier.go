package notifier

import (
	"fmt"
	"sync"
)

type Notifier interface {
	Send(message string) error
}

// core registry
// var (
// 	notifierMu sync.RWMutex
// 	Notifiers  = make(map[string]Notifier)
// )

type NotifierRegistry struct {
	mu       sync.RWMutex
	notifier map[string]Notifier
}

func NewNotifierRegistry() *NotifierRegistry {
	return &NotifierRegistry{
		notifier: make(map[string]Notifier),
	}
}

// Register đăng ký một Notifier vào hệ thống
func (inst *NotifierRegistry) Register(name string, n Notifier) {
	inst.mu.Lock()
	defer inst.mu.Unlock()

	if n == nil {
		panic("registry: không thể đăng ký 1 notifier nil")
	}

	if _, ok := inst.notifier[name]; ok {
		panic("registry: notifier " + name + " đã được đăng ký")
	}

	inst.notifier[name] = n
}

func (inst *NotifierRegistry) Get(name string) (Notifier, error) {
	inst.mu.RLock()
	defer inst.mu.RUnlock()
	if notifier, ok := inst.notifier[name]; ok {
		return notifier, nil
	}

	return nil, fmt.Errorf("Không tìm thấy notifier %s", name)
}

/* SMS Notifier */
type SMSNotifier struct{}

func (inst *SMSNotifier) Send(message string) error {
	fmt.Printf("Send sms: %s \n", message)
	return nil
}

/* EMAIL Notifier */
type EmailNotifier struct{}

func (inst *EmailNotifier) Send(message string) error {
	fmt.Printf("Send email: %s\n", message)
	return nil
}
