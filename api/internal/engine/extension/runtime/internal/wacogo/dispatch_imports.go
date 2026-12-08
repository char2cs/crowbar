package wacogo

func dispatchImports() (imports Imports) {
	return Imports{
		WallClock:   ctxWallClock{resolve: importsFrom},
		Random:      ctxRandom{resolve: importsFrom},
		Calls:       ctxCalls{resolve: importsFrom},
		Constraints: ctxConstraints{resolve: importsFrom},
		Decorations: ctxDecorations{resolve: importsFrom},
		Events:      ctxEvents{resolve: importsFrom},
		Folders:     ctxFolders{resolve: importsFrom},
		Fs:          ctxFs{resolve: importsFrom},
		Interop:     ctxInterop{resolve: importsFrom},
		Log:         ctxLog{resolve: importsFrom},
		Migration:   ctxMigration{resolve: importsFrom},
		Net:         ctxNet{resolve: importsFrom},
		Operations:  ctxOperations{resolve: importsFrom},
		Process:     ctxProcess{resolve: importsFrom},
		Secret:      ctxSecret{resolve: importsFrom},
		Settings:    ctxSettings{resolve: importsFrom},
		Spaces:      ctxSpaces{resolve: importsFrom},
		Storage:     ctxStorage{resolve: importsFrom},
		Threads:     ctxThreads{resolve: importsFrom},
	}
}
