package files

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func GetMoveFile() (tool mcp.Tool, handler server.ToolHandlerFunc) {
	return mcp.NewTool("move_file",
		mcp.WithDescription("Move or rename files and directories to a specified location"),
		mcp.WithString("source",
			mcp.Required(),
			mcp.Description("The full path of the file or directory to be moved or renamed"),
		),
		mcp.WithString("destination",
			mcp.Required(),
			mcp.Description("The target path where the file or directory should be moved or renamed to"),
		),
	), moveFileHandler
}

func moveFileHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	sourcePath, err := request.RequireString("source")
	if err != nil {
		return nil, err
	}

	destPath, err := request.RequireString("destination")
	if err != nil {
		return nil, err
	}

	err = moveFile(sourcePath, destPath)
	if err != nil {
		return nil, err
	}

	return mcp.NewToolResultText("Successfully moved file from " + sourcePath + " to " + destPath), nil
}
