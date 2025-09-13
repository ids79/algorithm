package simple

// Stack представляет собой универсальный стек.
type Stack[T any] struct {
	elements []T
}

// Push добавляет элемент в стек.
func (s *Stack[T]) Push(value T) {
	s.elements = append(s.elements, value)
}

// Pop удаляет и возвращает верхний элемент стека.
func (s *Stack[T]) Pop() (T, bool) {
	if len(s.elements) == 0 {
		var zero T // Возвращаем нулевое значение для типа T.
		return zero, false
	}
	last := s.elements[len(s.elements)-1]
	s.elements = s.elements[:len(s.elements)-1]
	return last, true
}
