package main

import (
	"fmt"

	"github.com/ahati/yoga-go-binding"
)

func main() {
	// Create a root container
	root := yoga.NewNode()
	defer root.Free()

	// Set container size
	root.SetWidth(400)
	root.SetHeight(300)
	root.SetFlexDirection(yoga.FlexDirectionRow)
	root.SetPadding(yoga.EdgeAll, 20)

	// Create left sidebar
	sidebar := yoga.NewNode()
	sidebar.SetWidth(100)
	sidebar.SetHeight(yoga.Undefined)
	root.InsertChild(sidebar, 0)

	// Create main content area
	content := yoga.NewNode()
	content.SetFlexGrow(1)
	content.SetMargin(yoga.EdgeLeft, 20)
	root.InsertChild(content, 1)

	// Calculate layout
	root.CalculateLayout(yoga.Undefined, yoga.Undefined, yoga.DirectionLTR)

	// Print results
	fmt.Println("Layout Results:")
	fmt.Printf("Root:      %.1f x %.1f\n", root.LayoutWidth(), root.LayoutHeight())
	fmt.Printf("Sidebar:   x=%.1f, y=%.1f, w=%.1f, h=%.1f\n",
		sidebar.LayoutLeft(), sidebar.LayoutTop(),
		sidebar.LayoutWidth(), sidebar.LayoutHeight())
	fmt.Printf("Content:   x=%.1f, y=%.1f, w=%.1f, h=%.1f\n",
		content.LayoutLeft(), content.LayoutTop(),
		content.LayoutWidth(), content.LayoutHeight())
}
