package agent

import (
	"context"
	"sync"
)

// DynamicProvider membungkus LLMProvider agar dapat diganti (hot-reload) di runtime
// tanpa merestart proses server Go.
type DynamicProvider struct {
	mu      sync.RWMutex
	current LLMProvider
}

func NewDynamicProvider(initial LLMProvider) *DynamicProvider {
	if initial == nil {
		initial = NewMockProvider()
	}
	return &DynamicProvider{current: initial}
}

func (d *DynamicProvider) Swap(next LLMProvider) {
	if next == nil {
		next = NewMockProvider()
	}
	d.mu.Lock()
	d.current = next
	d.mu.Unlock()
}

func (d *DynamicProvider) Name() string {
	d.mu.RLock()
	p := d.current
	d.mu.RUnlock()
	return p.Name()
}

func (d *DynamicProvider) Generate(ctx context.Context, systemPrompt string, messages []ChatMessage, tools []ToolDef) (*LLMResponse, error) {
	d.mu.RLock()
	p := d.current
	d.mu.RUnlock()
	return p.Generate(ctx, systemPrompt, messages, tools)
}
