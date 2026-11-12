package service

type MenuItem struct {
	Key      string `json:"key"`
	GroupKey string `json:"group_key"`
	TitleKey string `json:"title_key"`
	Path     string `json:"path"`
}

var standardMenuRegistry = []MenuItem{
	{Key: "workspace.dashboard", GroupKey: "nav.workspace", TitleKey: "nav.dashboard", Path: "/app"},
	{Key: "users.management", GroupKey: "nav.administration", TitleKey: "nav.users", Path: "/app/users"},
	{Key: "roles.management", GroupKey: "nav.administration", TitleKey: "nav.roles", Path: "/app/roles"},
	{Key: "settings.profile", GroupKey: "nav.settings", TitleKey: "nav.settings", Path: "/app/settings"},
}

func GetMenuRegistry() []MenuItem {
	return append([]MenuItem(nil), standardMenuRegistry...)
}

func IsValidMenuKey(key string) bool {
	for _, item := range standardMenuRegistry {
		if item.Key == key {
			return true
		}
	}
	return false
}
