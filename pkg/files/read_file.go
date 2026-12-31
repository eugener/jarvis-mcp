package files

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func GetReadFile() (tool mcp.Tool, handler server.ToolHandlerFunc) {

	return mcp.NewTool("read_file",
		mcp.WithDescription("Reads the contents of a file specified by its path"),
		mcp.WithString("path",
			mcp.Required(),
			mcp.Description("The full path to the file that should be read"),
		),
	), readFileHandler
}

func readFileHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {

	fileName, err := request.RequireString("path")
	if err != nil {
		return nil, err
	}

	content, err := readFile(fileName)
	if err != nil {
		return nil, err
	}

	return mcp.NewToolResultText("File read successfully. Content: " + content), nil
}
