package command

var Commands = map[string]Command{
	"aimassist":       Aimassist,
	"camerashake":     Camerashake,
	"clear":           Clear,
	"clearspawnpoint": Clearspawnpoint,
	"clone":           Clone,
	"tp":              Tp,
	"teleport":        Tp,
}
