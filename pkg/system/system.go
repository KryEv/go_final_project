package system

// Канал для завершения работы сервера
var Quit = make(chan struct{})

func CloseQuit() {
	close(Quit)
}
