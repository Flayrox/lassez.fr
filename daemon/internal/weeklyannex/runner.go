// Package weeklyannex isole l'ancienne grille hebdomadaire (weeklySlots) dans
// une boucle annexe optionnelle, complètement séparée du moteur principal en
// veille continue. Quand weeklySlots est vide (cas par défaut), la boucle
// n'interagit jamais avec le cycle principal.
package weeklyannex

import (
	"context"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/logger"
	"github.com/Flayrox/lassez.fr/daemon/internal/scheduler"
)

const idleCheckInterval = 60 * time.Second

// Start lance la boucle annexe des créneaux hebdomadaires (weeklySlots).
// Elle ne tourne qu'en complément : si aucun créneau n'est configuré, elle
// vérifie calmement la config sans jamais modifier la cadence principale.
func Start(ctx context.Context, resolver *config.Resolver, logInst *logger.Logger, onTrigger func(label string)) {
	if resolver == nil || onTrigger == nil {
		return
	}
	for {
		settings, _ := resolver.Settings()
		delay, label, active := NextDelay(settings, time.Now())
		if !active {
			timer := time.NewTimer(idleCheckInterval)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
			continue
		}

		if logInst != nil {
			logInst.Info("Annexe", "📅 Créneau hebdomadaire annexe prévu : "+label)
		}

		// Réveille régulièrement (max 1 min) afin de prendre en compte une
		// modification ou suppression des weeklySlots sans attendre plusieurs jours.
		wait := delay
		isReCheck := false
		if wait > idleCheckInterval {
			wait = idleCheckInterval
			isReCheck = true
		}

		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}

		if isReCheck {
			continue
		}
		onTrigger(label)
	}
}

// NextDelay calcule le délai vers le prochain créneau weeklySlots s'il y en a
// au moins un configuré. Retourne active=false lorsque l'annexe est vide.
func NextDelay(settings map[string]any, now time.Time) (delay time.Duration, label string, active bool) {
	if settings == nil {
		return 0, "", false
	}
	schedule, _ := settings["daemonSchedule"].(string)
	trimmed := strings.TrimSpace(schedule)
	if trimmed == "" || trimmed == "[]" || trimmed == "{}" {
		return 0, "", false
	}

	annexSettings := map[string]any{
		"schedulingMode":        "calendar",
		"daemonSchedule":        trimmed,
		"schedulingTimezone":    settings["schedulingTimezone"],
		"schedulingActiveFrom":  settings["schedulingActiveFrom"],
		"schedulingActiveUntil": settings["schedulingActiveUntil"],
	}
	next := scheduler.Compute(annexSettings, now)
	if next.Delay <= 0 || strings.HasPrefix(next.Label, "inactive") {
		return 0, next.Label, false
	}
	return next.Delay, next.Label, true
}
