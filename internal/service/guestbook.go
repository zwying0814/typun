package service

import "sync"

// Guestbook 是内存留言板（P0 保持原行为：进程内存储，不落库）。
type Guestbook struct {
	mu       sync.Mutex
	messages []Message
}

// Message 是留言条目（与 view.Message 字段一致，独立定义避免循环依赖）。
type Message struct {
	Name, Time, Text string
}

func NewGuestbook(initial []Message) *Guestbook {
	return &Guestbook{messages: initial}
}

func (g *Guestbook) List() []Message {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make([]Message, len(g.messages))
	copy(out, g.messages)
	return out
}

func (g *Guestbook) Add(name, text string) {
	if name == "" {
		name = "匿名"
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.messages = append([]Message{{Name: name, Time: "刚刚", Text: text}}, g.messages...)
}
