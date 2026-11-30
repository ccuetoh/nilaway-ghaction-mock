package smoke

func pointer() *int { return new(int) }

func Value() int { return *pointer() }
