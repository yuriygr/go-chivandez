// при загрузке настроек
ignoredUsers := make(map[string]struct{}, len(settings.IgnoredUsers))
for _, u := range settings.IgnoredUsers {
    ignoredUsers[strings.ToLower(u)] = struct{}{}
}

// проверка O(1) вместо O(n)
func (b *Chatbot) IsIgnoredUser(username string) bool {
    _, ok := b.ignoredUsers[strings.ToLower(username)]
    return ok
}