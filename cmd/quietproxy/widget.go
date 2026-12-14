package main

import (
	"errors"
	"net"
	"net/url"
	"os"
	"strings"
	"time"
)

func frameOrigin() (string, error) {
	raw := os.Getenv("WIDGET_ORIGIN")
	if raw == "" {
		return "'none'", nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || strings.ContainsAny(raw, "*;,'\" \t\r\n%") || raw != u.Scheme+"://"+u.Host {
		return "", errors.New("WIDGET_ORIGIN must be a single exact HTTP(S) origin without a path")
	}
	return raw, nil
}

func proxyHost(host string) string {
	if v := os.Getenv("PROXY_HOST"); v != "" {
		return v
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		return h
	}
	return strings.Trim(host, "[]")
}

func (d display) Date(t time.Time) string { return d.Config.format(t) }
func (d display) ZoneText() string        { return zoneLabel(d.Status.Clock) }

type householdLabels struct {
	Home, Create, CreateError, Capacity, Details, Chat, Media, Host, Server, DateLabel, Connected, Idle, Now, Widget, Ports, Selected, Example string
}

var homeText = map[string]householdLabels{
	"pt": {
		Home: "Perfis da casa", Create: "Criar perfil", CreateError: "Escolha um nome diferente, com até 80 bytes.", Capacity: "Nenhum par de portas disponível. Confira as portas e o limite de 32 perfis.",
		Details: "Dados de conexão", Chat: "Conversa", Media: "Mídia", Host: "Servidor", Server: "Horário do servidor", DateLabel: "Formato da data", Connected: "Conexões TCP abertas", Idle: "Sem conexão aberta", Now: "Agora", Widget: "Widget da casa",
		Ports: "No Docker, publique este par uma única vez. Mescle as portas no compose.override.yaml e execute docker compose up -d.", Selected: "Widget deste perfil", Example: "Se o proxy usa outro endereço, configure PROXY_HOST.",
	},
	"en": {
		Home: "Household profiles", Create: "Create profile", CreateError: "Choose a unique name up to 80 bytes.", Capacity: "No free port pair. Check bindings and the 32-profile limit.",
		Details: "Connection details", Chat: "Chat", Media: "Media", Host: "Server", Server: "Server time", DateLabel: "Date format", Connected: "Open TCP connections", Idle: "No open connection", Now: "Now", Widget: "Household widget",
		Ports: "In Docker, publish this pair once. Merge these ports into compose.override.yaml and run docker compose up -d.", Selected: "Profile widget", Example: "Set PROXY_HOST if the relay uses a different address.",
	},
}

func (d display) Formats() []string {
	return []string{"DD-MM-YYYY", "DD/MM/YYYY", "YYYY-MM-DD", "MM/DD/YYYY"}
}
