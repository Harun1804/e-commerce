package hierarchy

// BuildTree arranges flat items into a recursive parent-child structure.
// Orphaned items are returned as roots so data is not silently dropped.
func BuildTree[T any, K comparable](
	items []T,
	getID func(T) K,
	getParentID func(T) *K,
	setChildren func(*T, []T),
) []T {
	itemByID := make(map[K]T, len(items))
	childrenByParentID := make(map[K][]K, len(items))
	rootIDs := make([]K, 0)

	for _, item := range items {
		id := getID(item)
		itemByID[id] = item
	}

	for _, item := range items {
		id := getID(item)
		parentID := getParentID(item)
		if parentID == nil {
			rootIDs = append(rootIDs, id)
			continue
		}

		if _, ok := itemByID[*parentID]; !ok {
			rootIDs = append(rootIDs, id)
			continue
		}

		childrenByParentID[*parentID] = append(childrenByParentID[*parentID], id)
	}

	visiting := make(map[K]bool, len(items))
	visited := make(map[K]bool, len(items))

	var buildNode func(id K) (T, bool)
	buildNode = func(id K) (T, bool) {
		item, ok := itemByID[id]
		if !ok || visiting[id] {
			var zero T
			return zero, false
		}

		visiting[id] = true
		childIDs := childrenByParentID[id]
		children := make([]T, 0, len(childIDs))
		for _, childID := range childIDs {
			child, ok := buildNode(childID)
			if ok {
				children = append(children, child)
			}
		}
		visiting[id] = false
		visited[id] = true

		setChildren(&item, children)
		return item, true
	}

	roots := make([]T, 0, len(rootIDs))
	for _, rootID := range rootIDs {
		root, ok := buildNode(rootID)
		if ok {
			roots = append(roots, root)
		}
	}

	for id := range itemByID {
		if visited[id] {
			continue
		}

		root, ok := buildNode(id)
		if ok {
			roots = append(roots, root)
		}
	}

	return roots
}
