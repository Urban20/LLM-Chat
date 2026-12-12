package menu

import (
	"LLM-Chat/utilidades"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/pterm/pterm"
)

type Carga struct {
	estados  []string
	cargando bool
	tiempo   time.Duration
	wg       *sync.WaitGroup
}

func Logo() {

	logo := ` ██╗     ██╗     ███╗   ███╗       ██████╗██╗  ██╗ █████╗ ████████╗
 ██║     ██║     ████╗ ████║      ██╔════╝██║  ██║██╔══██╗╚══██╔══╝
 ██║     ██║     ██╔████╔██║█████╗██║     ███████║███████║   ██║   
 ██║     ██║     ██║╚██╔╝██║╚════╝██║     ██╔══██║██╔══██║   ██║   
 ███████╗███████╗██║ ╚═╝ ██║      ╚██████╗██║  ██║██║  ██║   ██║   
 ╚══════╝╚══════╝╚═╝     ╚═╝       ╚═════╝╚═╝  ╚═╝╚═╝  ╚═╝   ╚═╝   `

	lineas := strings.Split(logo, "\n")

	fmt.Print("\n\n")

	for _, l := range lineas {

		pterm.DefaultCenter.Printf(" %s %s %s", utilidades.ANIL, l, utilidades.RESET)
	}
	utilidades.Centrar(utilidades.VERSION)

	fmt.Print(utilidades.RESET)

}

func (p *Carga) Iniciar() {

	fmt.Print("\n\n" + utilidades.OCULTAR_CURSOR)
	defer fmt.Print(utilidades.MOSTRAR_CURSOR)

	p.wg.Add(1)
	defer p.wg.Done()

	var i int

	go func() {
		for p.cargando {

			if i > len(p.estados)-1 {
				i = 0
			}

			fmt.Printf("\r%s", p.estados[i])
			i++
			time.Sleep(time.Millisecond * p.tiempo)

		}
	}()

}

func (p *Carga) Detener() {

	p.cargando = false
	p.wg.Wait()
	fmt.Print("\r" + strings.Repeat(" ", len(p.estados[0])))
}

func CrearCarga() Carga {

	c := Carga{

		estados:  []string{"|", "/", "─", "\\"},
		cargando: true,
		tiempo:   100, // en milisegundos
		wg:       &sync.WaitGroup{}}

	return c

}
