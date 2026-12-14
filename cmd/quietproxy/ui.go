package main

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type labels struct {
	On, Off, Enable, Disable, Note, Allowed, Paused                                          string
	Light, Dark, Auto, ThemeLabel                                                            string
	Profile, Timing, PauseFor, AllowFor, Tomorrow, Custom, Cancel, Until, Next, None, Left   string
	Weekly, Enabled, ZoneLabel, DefaultLabel, NameLabel, Help, Copy, Workdays, Weekend, Save string
	Days                                                                                     []string
	Reasons                                                                                  map[string]string
	Invalid                                                                                  string
}

var languages = map[string]labels{
	"pt": {
		On: "Conexões permitidas", Off: "Conexões pausadas", Enable: "Permitir conexão", Disable: "Pausar conexão",
		Allowed: "O proxy está permitindo o tráfego deste perfil.", Paused: "O proxy cortou as conexões deste perfil. Novas conexões ficam pausadas até a próxima liberação.",
		Note:  "Os apps ainda podem se conectar diretamente.",
		Light: "Claro", Dark: "Escuro", Auto: "Sistema", ThemeLabel: "Tema",
		Profile: "Perfil", Timing: "Mais opções", PauseFor: "Pausar por", AllowFor: "Permitir por", Tomorrow: "Até amanhã", Custom: "Até a data e hora escolhidas", Cancel: "Voltar ao modo automático", Until: "Até", Next: "Próxima mudança automática", None: "Nenhuma", Left: "min restantes",
		Weekly: "Programação semanal", Enabled: "Usar programação semanal", ZoneLabel: "Fuso personalizado (opcional)", DefaultLabel: "Permitir por padrão sem programação", NameLabel: "Nome do perfil",
		Help: "Horários permitidos. Deixe em branco para pausar ou use 00:00-24:00 para o dia inteiro. Separe períodos com vírgulas. 22:00-02:00 continua no dia seguinte.",
		Copy: "Copiar horários", Workdays: "Dias úteis", Weekend: "Fim de semana", Save: "Salvar programação",
		Days:    []string{"Segunda", "Terça", "Quarta", "Quinta", "Sexta", "Sábado", "Domingo"},
		Reasons: map[string]string{"default": "Padrão do perfil", "manual": "Controle manual até você mudar", "temporary": "Exceção temporária", "schedule": "Programação semanal", "error": "Erro nos dados. Encaminhamento pausado. Verifique o volume e restaure o backup."},
		Invalid: "Confira o nome, o fuso e os horários. Use uma data futura para uma exceção.",
	},
	"en": {
		On: "Connections allowed", Off: "Connections paused", Enable: "Allow connection", Disable: "Pause connection",
		Allowed: "The proxy is allowing traffic for this profile.", Paused: "The proxy closed this profile’s connections. New connections will wait until forwarding is allowed again.",
		Note:  "Apps may still connect directly.",
		Light: "Light", Dark: "Dark", Auto: "System", ThemeLabel: "Theme",
		Profile: "Profile", Timing: "More options", PauseFor: "Pause for", AllowFor: "Allow for", Tomorrow: "Until tomorrow", Custom: "Until selected date and time", Cancel: "Return to automatic mode", Until: "Until", Next: "Next automatic change", None: "None", Left: "min left",
		Weekly: "Weekly schedule", Enabled: "Use weekly schedule", ZoneLabel: "Custom time zone (optional)", DefaultLabel: "Allow by default without a schedule", NameLabel: "Profile name",
		Help: "Allowed hours. Leave blank to pause or enter 00:00-24:00 for all day. Separate ranges with commas. 22:00-02:00 continues into the next day.",
		Copy: "Copy hours", Workdays: "Weekdays", Weekend: "Weekend", Save: "Save schedule",
		Days:    []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"},
		Reasons: map[string]string{"default": "Profile default", "manual": "Manual until you change it", "temporary": "Temporary override", "schedule": "Weekly schedule", "error": "Data error. Forwarding paused. Check the volume and restore the backup."},
		Invalid: "Check the name, time zone and intervals. Choose a future time for an override.",
	},
}

type display struct {
	householdLabels
	Admin, Compact bool
	HostName       string
	LocalClock     string
	labels
	Lang, Token, Theme, Nonce string
	Active                    bool
	Config                    config
	Status                    status
	Profiles                  []status
	Minutes                   int
	BoundaryMS                int64
}

func (p *profile) form(f url.Values) error {
	switch f.Get("action") {
	case "cancel":
		return p.update(clearHold)
	case "schedule":
		return p.update(func(c *config) error {
			c.Name = strings.TrimSpace(f.Get("name"))
			if f.Has("date_format") {
				c.DateFormat = f.Get("date_format")
			}
			if c.DateFormat == "" {
				c.DateFormat = "DD-MM-YYYY"
			}
			c.Default = f.Has("default")
			zone := strings.TrimSpace(f.Get("zone"))
			if zone == "" {
				zone = "Local"
			}
			c.Schedule = schedule{f.Has("enabled"), zone, f["day"]}
			return nil
		})
	case "":
	default:
		return errors.New("invalid_action")
	}
	state := f.Get("state")
	if state != "on" && state != "off" {
		return errors.New("invalid_state")
	}
	allow := state == "on"
	period := f.Get("period")
	if period == "" {
		return p.hold(allow, nil)
	}
	return p.update(func(c *config) error {
		now := p.now()
		var end time.Time
		switch period {
		case "tomorrow", "custom":
			value := "tomorrow"
			if period == "custom" {
				value = f.Get("end")
			}
			var err error
			end, err = deadline(value, now, p.week.zone)
			if err != nil || end.Year() > 9998 {
				return errors.New("invalid_time")
			}
		case "15", "30", "60", "120", "240", "480":
			n, _ := strconv.Atoi(period)
			end = now.Add(time.Duration(n) * time.Minute)
		default:
			return errors.New("invalid_duration")
		}
		c.Override = &override{allow, &end}
		return nil
	})
}
