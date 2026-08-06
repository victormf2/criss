package z

func Map[Tin any, Tout any](slice []Tin, fnMap func(int, Tin) Tout) []Tout {
	newSlice := make([]Tout, len(slice))
	for i, v := range slice {
		o := fnMap(i, v)
		newSlice[i] = o
	}
	return newSlice
}

func MapFilter[TIn any, TOut any](slice []TIn, fnMap func(int, TIn) (TOut, bool)) []TOut {
	newSlice := make([]TOut, 0, len(slice))
	for i, v := range slice {
		value, ok := fnMap(i, v)
		if ok {
			newSlice = append(newSlice, value)
		}
	}
	return newSlice
}

func WithIndex[TIn any, TOut any](fn func(TIn) TOut) func(int, TIn) TOut {
	return func(i int, t TIn) TOut {
		return fn(t)
	}
}

func WithIndex2[TIn any, TOut0 any, TOut1 any](fn func(TIn) (TOut0, TOut1)) func(int, TIn) (TOut0, TOut1) {
	return func(i int, t TIn) (TOut0, TOut1) {
		return fn(t)
	}
}

func SliceAs[Tin any, Tout any](slice []Tin) []Tout {
	return Map(slice, func(_ int, v Tin) Tout {
		var a any = v
		return a.(Tout)
	})
}
