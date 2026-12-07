// Package otui (orchard tui)
package otui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/aerth/mostly/mllm"
	"github.com/aerth/orchard"
	"github.com/aerth/orchard-tui/pkg/chatmodel"
	"github.com/aerth/orchard-tui/pkg/testmodels/datamodel"
)

func InitialModel(ocfg orchard.Config, convo mllm.ChatMessages) tea.Model {
	if false {
		return &datamodel.M{Config: &ocfg, Convo: convo}
	}
	return &chatmodel.M{Config: ocfg, Convo: convo}
}
