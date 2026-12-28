package download

import (
	"github.com/pufferpanel/pufferpanel/v3"
	"github.com/pufferpanel/pufferpanel/v3/logging"
)

type Download struct {
	Files []string
}

func (d Download) Run(args pufferpanel.RunOperatorArgs) pufferpanel.OperationResult {
	env := args.Environment

	for _, file := range d.Files {
		logging.Info.Printf("Download file from %s", file)
		env.DisplayToConsole(true, "Downloading file %s\n", file)

		err := pufferpanel.DownloadFile(file, args.Server.GetFileServer(), "", args.Environment)
		if err != nil {
			return pufferpanel.OperationResult{Error: err}
		}
	}
	return pufferpanel.OperationResult{Error: nil}
}
