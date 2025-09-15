run:
	go build .\cmd\booktracker
	.\booktracker -config-path='config.yaml'