package tools

import (
	"golang-fixedasset-mongo-backend/backend/dto"
	"sort"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TreeNode struct {
	ID        primitive.ObjectID `json:"_id"`
	MainID    string             `json:"mainId"`
	Name      string             `json:"name"`
	Icon      string             `json:"icon"`
	Sort      int                `json:"sort"`
	Type      int                `json:"type"`
	Path      string             `json:"path"`
	Expand    bool               `json:"expand,omitempty"`
	Childrens []*TreeNode        `json:"childrens,omitempty"`
}

func BuildSortedTree(data []dto.SysMenuChildrens) []*dto.SysMenuChildrens {
	nodeMap := make(map[string]*dto.SysMenuChildrens, len(data))

	for i := range data {
		item := data[i]
		item.Childrens = []*dto.SysMenuChildrens{} // 初始化空 Slice
		nodeMap[item.ID.Hex()] = &item
	}

	var tree []*dto.SysMenuChildrens

	for _, item := range data {
		current := nodeMap[item.ID.Hex()]
		if item.MainId != "" {
			if parent, exists := nodeMap[item.MainId]; exists {
				parent.Childrens = append(parent.Childrens, current)
			} else {
				tree = append(tree, current)
			}
		} else {
			tree = append(tree, current)
		}
	}

	var sortTree func(nodes []*dto.SysMenuChildrens)
	sortTree = func(nodes []*dto.SysMenuChildrens) {
		sort.Slice(nodes, func(i, j int) bool {
			return nodes[i].Sort < nodes[j].Sort
		})

		for _, node := range nodes {
			if len(node.Childrens) > 0 {
				sortTree(node.Childrens)
			}
		}
	}

	sortTree(tree)
	return tree
}
