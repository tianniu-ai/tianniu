package agent

import (
	"errors"
	"strings"
	"sync"

	log "github.com/sirupsen/logrus"
	"github.com/tianniu-ai/tianniu/pkg/agent/context"
	"github.com/tianniu-ai/tianniu/pkg/agent/mcp"
	"github.com/tianniu-ai/tianniu/pkg/agent/memory"
	skill2 "github.com/tianniu-ai/tianniu/pkg/agent/skill"
	"github.com/tianniu-ai/tianniu/pkg/agent/tool"
	"github.com/tianniu-ai/tianniu/pkg/repository"
	"github.com/tianniu-ai/tianniu/pkg/shared"
)

type Manager struct {
	repo         *repository.SQLStore
	tools        []tool.Tool
	systemPrompt string
	mcpClients   []*mcp.Client
	policies     []context.Policy
	memory       memory.Memory
	skillManager *skill2.Manager

	agents map[string]*Agent
	sync.RWMutex
}

func NewManager(
	repo *repository.SQLStore,
	systemPrompt string,
	tools []tool.Tool,
	mcpClients []*mcp.Client,
	policies []context.Policy,
	memory memory.Memory,
	skillManager *skill2.Manager) *Manager {
	manger := &Manager{
		repo:         repo,
		tools:        tools,
		systemPrompt: systemPrompt,
		mcpClients:   mcpClients,
		policies:     policies,
		memory:       memory,
		skillManager: skillManager,
		agents:       make(map[string]*Agent),
	}
	return manger
}

func (m *Manager) GetAgent(userId, conversationId string) (*Agent, error) {
	modelConf, err := m.ResolveModelConfig(userId)
	if err != nil {
		return nil, err
	}

	m.RLock()
	agent, ok := m.agents[conversationId]
	m.RUnlock()
	if ok {
		agent.SetModelConfig(modelConf)
		return agent, nil
	}

	m.Lock()
	defer m.Unlock()

	if agent, ok := m.agents[conversationId]; ok {
		agent.SetModelConfig(modelConf)
		return agent, nil
	}

	engine := context.NewContextEngine(m.memory, userId, conversationId, m.policies, m.repo)

	skillTools := m.loadSkillTools(userId)

	agent = NewAgent(modelConf, m.systemPrompt, m.tools, skillTools, m.mcpClients, engine)
	m.agents[conversationId] = agent

	return agent, nil
}

// ErrNoActiveModelConfig is returned when the user has no active, complete
// model configuration yet.
var ErrNoActiveModelConfig = errors.New("no active model configured")

// ResolveModelConfig returns the active model config for a user. It returns
// ErrNoActiveModelConfig when the user has not configured and activated a model.
func (m *Manager) ResolveModelConfig(userId string) (shared.ModelConfig, error) {
	if m.repo != nil {
		if cfg, err := m.repo.GetActiveLLMConfig(userId); err == nil && cfg != nil &&
			strings.TrimSpace(cfg.BaseURL) != "" && strings.TrimSpace(cfg.Model) != "" {
			return shared.ModelConfig{
				BaseURL:       cfg.BaseURL,
				ApiKey:        cfg.APIKey,
				Model:         cfg.Model,
				ContextWindow: cfg.ContextWindow,
			}, nil
		}
	}
	return shared.ModelConfig{}, ErrNoActiveModelConfig
}

func (m *Manager) loadSkillTools(userId string) []tool.Tool {
	if m.skillManager == nil {
		log.Warn("skill manager is nil, skipping skill tool loading")
		return nil
	}

	skills, err := m.skillManager.GetSkillsForUser(userId)
	if err != nil {
		log.Warnf("failed to get skills for user '%s': %v", userId, err)
		return nil
	}

	if len(skills) == 0 {
		log.Debugf("no skills found for user '%s'", userId)
		return nil
	}

	var tools []tool.Tool
	for _, s := range skills {
		if s.Status != skill2.SkillStatusEnabled {
			log.Debugf("skill '%s' is not enabled, skipping", s.Name)
			continue
		}
		skillTool := skill2.NewSkillTool(s, skill2.SkillToolConfig{})
		tools = append(tools, skillTool)
		log.Debugf("added skill tool '%s' for user '%s'", skillTool.ToolName(), userId)
	}

	log.Infof("loaded %d skill tools for user '%s'", len(tools), userId)
	return tools
}
