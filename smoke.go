package smoke

func pointer() *int { return nil }

func Value() int { return *pointer() }
