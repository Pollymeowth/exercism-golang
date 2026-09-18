package clock
import (
    "fmt"
)
type Clock struct {
    hours 		int
    minutes 	int
}

func New(h, m int) Clock {
	// Converte tudo para minutos totais do dia (24h * 60m = 1440m)
    totalMinutes := (h*60 + m) % (24*60)
    if totalMinutes < 0{
        totalMinutes += 24*60
    }
    return Clock{
        hours: totalMinutes / 60,
        minutes: totalMinutes % 60,
    }
}

func (c Clock) Add(m int) Clock {
	return New(c.hours, c.minutes + m)
}

func (c Clock) Subtract(m int) Clock {
	return New(c.hours, c.minutes - m)
}

func (c Clock) String() string {
	return fmt.Sprintf("%02d:%02d", c.hours, c.minutes)
}
