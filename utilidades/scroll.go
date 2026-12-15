package utilidades

import (
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/term"
)

type Scroll struct {
	delta                        int
	inicio                       int
	fin                          int
	renglones                    []string
	fd                           int
	tam_renglones                int
	instrucciones_desplazamiento string
	instruccion_secundaria       string
	separador                    string
	habilitarClipboard           bool
	textoClipboard               []byte
}

func (s Scroll) SetInstruccionDesplazamiento(instruccion ...string) *Scroll {

	s.instrucciones_desplazamiento = strings.Join(instruccion, s.separador)

	return &s

}

func (s Scroll) SetInstruccionSecundaria(instruccion ...string) *Scroll {

	s.instruccion_secundaria = strings.Join(instruccion, s.separador)

	return &s

}

func (s Scroll) SetSeparador(sep string) *Scroll {

	s.separador = sep

	return &s

}

func (s Scroll) Renderizar(texto string) *Scroll {

	s.renglones = strings.Split(texto, "\n")
	s.tam_renglones = len(s.renglones)

	return &s

}

func (s Scroll) imprimirScroll(renglon []string) error {

	LimpiezaRapida()
	var t string
	var err error

	for _, l := range renglon {

		t += fmt.Sprint("\r", l, "\n")
	}

	fmt.Print(t)

	_, Yactual, err := term.GetSize(Stdout_fd) //recalculo la dimension "y" de terminal en cada actualizacion de scroll

	if err != nil {

		return err
	}

	MoverCursor(0, Yactual, fmt.Sprint(FONDO_VERDE, s.instrucciones_desplazamiento, RESET))

	return err
}

func (s Scroll) teclaCopiar(tecla []byte) {

	if tecla[0] == 'c' {

		fmt.Println()
		if s.habilitarClipboard {

			SetearClipboard(s.textoClipboard)

			Info("se copio al portapapeles")

		} else {

			Advertencia("copiar al portapapeles deshabilitado")
		}

		time.Sleep(time.Second * 1)

	}

}

func teclasScroll(s *Scroll, tecla []byte) bool {

	flechas := tecla[2]

	s.teclaCopiar(tecla)

	if tecla[0] == 'q' {

		return true

	}

	if flechas == KEY_ABAJO || tecla[0] == 's' {

		s.fin++
		s.inicio++

	} else if flechas == KEY_ARRIBA || tecla[0] == 'w' {

		s.inicio--
		s.fin--

	}

	return false

}

func detectarTecla() []byte {

	buffer := make([]byte, 3)

	os.Stdin.Read(buffer)

	return buffer

}

func (s Scroll) SetClipboard(cond bool) *Scroll {

	s.habilitarClipboard = cond

	return &s

}

func (s Scroll) SetTextoClipboard(data []byte) *Scroll {

	s.textoClipboard = data

	return &s

}

func (s Scroll) Iniciar() error {

	LimpiezaRapida()
	fmt.Print(OCULTAR_CURSOR)

	st, err := term.MakeRaw(s.fd)

	if err != nil {

		return err
	}

	defer func() {

		err = term.Restore(s.fd, st)
	}()

	if s.fin >= s.tam_renglones {

		s.SetInstruccionDesplazamiento(s.instruccion_secundaria).imprimirScroll(s.renglones)

		tecla := detectarTecla()
		s.teclaCopiar(tecla)

		return nil

	}

	if err := s.imprimirScroll(s.renglones[s.inicio:s.fin]); err != nil {

		return err
	}

	for {

		tecla := detectarTecla()

		interrupcion := teclasScroll(&s, tecla)

		if interrupcion {

			break

		}

		if s.fin > s.tam_renglones-1 {

			s.fin = s.tam_renglones - 1
			s.inicio = s.fin - s.delta

		}

		if s.inicio <= 0 {

			s.inicio = 0
			s.fin = s.inicio + s.delta
		}

		if err := s.imprimirScroll(s.renglones[s.inicio:s.fin]); err != nil {

			return err
		}

	}

	return err

}

func CrearScroll(alto int) *Scroll {

	n_delta := alto - 3

	s := Scroll{delta: n_delta,
		inicio:             0,
		fin:                n_delta,
		fd:                 Stdin_fd,
		separador:          " | ",
		habilitarClipboard: false,
	}

	copiar := "[ c ] copiar respuesta"

	return s.
		SetInstruccionDesplazamiento("[Q para cancelar]", "[↑ ↓ / w s / scroll] para desplazarse", copiar).
		SetInstruccionSecundaria("[presionar cualquier tecla]", copiar)

}
