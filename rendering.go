package main

import (
	"fmt"

	"github.com/aerth/mostly/mllm"
)

func (m *model) WithError(v error) model {
	return m.withAnyAux(v)
}

func (m *model) printf(f string, v ...any) model {
	return m.withAnyAux(fmt.Sprintf(f, v...))
}

func (m *model) WithTextMessage(v string) model {
	return m.withAnyAux(v)
}

func (m *model) withAnyAux(v any) model {
	latest := mllm.Message{}.ToThreadMessage("", m.threadID)
	latest.Aux = v
	m.convo = append(m.convo, *latest)
	m.renderConvo(false)
	m.viewport.GotoBottom()
	return *m
}

func RemoveEmpty(v mllm.ChatMessage) bool {
	return v.IsEmpty()
}
