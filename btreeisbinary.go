package piscine

func BTreeIsBinary(root *TreeNode) bool {
	return isBSTRecursive(root, "", "")
}

func isBSTRecursive(node *TreeNode, min string, max string) bool {
	if node == nil {
		return true
	}

	if min != "" && node.Data <= min {
		return false
	}

	if max != "" && node.Data >= max {
		return false
	}

	return isBSTRecursive(node.Left, min, node.Data) &&
		isBSTRecursive(node.Right, node.Data, max)
}
