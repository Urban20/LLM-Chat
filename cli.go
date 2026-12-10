package main

import (
	consola "LLM-Chat/ansi"
	"LLM-Chat/menu"
	"LLM-Chat/prompts"
	"LLM-Chat/utilidades"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"

	"golang.org/x/term"
)

const (
	HOST_DEFAULT    = "localhost"
	PUERTO_DEFAULT  = 11434
	CTX_DEFAULT     = 16_000
	TEMP_DEFAULT    = 0.5
	TIMEOUT_DEFAULT = 5.0
)

func notificacion_salir() {

	s := make(chan os.Signal, 1)

	signal.Notify(s, syscall.SIGINT)

	<-s

	utilidades.Salir()

}

var (
	conserr        = consola.Iniciar_ANSI()
	host_selec     = flag.String("host", HOST_DEFAULT, "url al enpoint de Ollama")
	puerto_selec   = flag.Int("puerto", PUERTO_DEFAULT, "puerto donde se escucha el endpoint")
	ctx            = flag.Int("ctx", CTX_DEFAULT, "cantidad de contexto que usa el LLM")
	temp           = flag.Float64("temp", TEMP_DEFAULT, "temperatura del LLM")
	timeout        = flag.Float64("timeout", TIMEOUT_DEFAULT, "tiempo de espera para la conexion inicial")
	Output         = flag.Bool("o", false, "guarda las respuestas del LLM en un archivo .md")
	Keep_alive_min = flag.Int("ka", 5, "keep alive (tiempo en minutos que permanece el modelo en memoria)")
)

func Mostrar_historial(historial []utilidades.Respuesta_LLM) error {

	var h string

	x, y, err := term.GetSize(utilidades.Stdout_fd)

	if err != nil {
		return err
	}

	render, err := utilidades.CrearNuevoRender(x)

	if err != nil {

		return err
	}

	for _, rta := range historial {

		md, _ := utilidades.FormatearMarkdown(rta.Tiempo, rta.Prompt, rta.Modelo, rta.Respuesta_raw, render)

		h += fmt.Sprint("---", "\n", md, "\n", "---")

	}

	scroll := utilidades.Crear_scroll(y).Renderizar(h)

	if err := scroll.Iniciar(); err != nil {

		return err

	}

	return nil

}

func iniciar_conversacion(archivo_prompt utilidades.Prompt_archivo, box utilidades.Box_info, endpoint string, chat bool, imagenes []string, historial *[]utilidades.Respuesta_LLM) error {

	prompt := utilidades.Input_multilinea("Prompt") //prompt del usuario

	if utilidades.String_vacio(prompt) {

		return errors.New("prompt vacio")
		// esta pensado para salir del input

	}

	carga := menu.Crear_carga()

	wg := sync.WaitGroup{}

	go carga.Iniciar(&wg)

	if err := prompts.Comunicacion(archivo_prompt.Prompt, prompt, box, endpoint, &carga, &wg, chat, imagenes, historial); err != nil {
		fmt.Print("\n")
		utilidades.Advertencia(err)
		time.Sleep(time.Second * utilidades.TIEMPO_PAUSA)
	}

	return nil

}

func iniciar_prompts(url string, box utilidades.Box_info) error {

	opciones := []string{fmt.Sprintf("%sVolver%s", utilidades.ANIL, utilidades.RESET), "Borrar contexto", "Adjuntar archivos de texto plano", "Eliminar archivos adjuntos", "Adjuntar imagen", "Ingresar prompt", "Mostrar historial"}

	api_chat := fmt.Sprintf("%s/chat", url)
	api_generate := fmt.Sprintf("%s/generate", url)

	historial := []utilidades.Respuesta_LLM{}

	var archivo_prompt utilidades.Prompt_archivo

	for {

		box.Box_informacion()

		seleccion, _ := menu.CrearMenu().
			SetOpciones(opciones).
			SetPaginar(false).
			Desplegar()

		switch seleccion {

		case opciones[0]:

			prompts.Descargar_modelo(box.Modelo, api_chat)

			return nil

		case opciones[1]:

			utilidades.Limpieza_rapida()
			prompts.Borrar_memoria()

		case opciones[2]:

			arch_list := utilidades.Abrir_selector_archivos()

			if utilidades.Slice_vacio(arch_list) {

				continue
			}

			data, err := utilidades.Archivo_a_prompt(arch_list)

			archivo_prompt = data

			if err != nil {
				// se sale del menu de chat pero la memoria del llm no se toca
				return err

			}

		case opciones[3]:

			archivo_prompt.Borrar_informacion()

		case opciones[4]:

			imgs := utilidades.Abrir_selector_archivos()

			imagenes, imgerr := utilidades.Imagen_a_base64(imgs...)

			if imgerr != nil {

				return imgerr
			}

			if utilidades.Slice_vacio(imagenes) {

				continue
			}

			utilidades.Mostrar_archivos(imgs)

			if err := iniciar_conversacion(archivo_prompt, box, api_generate, false, imagenes, &historial); err != nil {

				return err
			}

		case opciones[5]:

			utilidades.Mostrar_archivos(archivo_prompt.Archivos)

			if err := iniciar_conversacion(archivo_prompt, box, api_chat, true, []string{}, &historial); err != nil {

				continue
			}
		case opciones[6]:

			Mostrar_historial(historial)

		}
	}

}

func listar_modelos_disponibles(url string) []string {

	tags := fmt.Sprintf("%s/tags", url)

	resp, resperr := http.Get(tags)

	modelos_disponibles := []string{}

	var modelos prompts.Modelos

	if resperr != nil {

		return modelos_disponibles
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {

		return modelos_disponibles
	}

	data, rderr := io.ReadAll(resp.Body)

	if rderr != nil {

		return modelos_disponibles
	}

	if jsonerr := json.Unmarshal(data, &modelos); jsonerr != nil {

		return modelos_disponibles
	}

	for _, modelo := range modelos.Models {

		modelos_disponibles = append(modelos_disponibles, modelo.Model)
	}

	return modelos_disponibles

}

func checkear_status(url string, tiempo time.Duration) error {

	status := fmt.Sprintf("%s/version", url) // cambie status por version porque (/status) no siempre esta disponible

	c := http.Client{

		Timeout: time.Second * tiempo,
	}

	resp, err := c.Get(status)

	if err != nil {

		return fmt.Errorf("Ocurrio un problema: %v", err)

	}

	defer resp.Body.Close()

	if resp.StatusCode == 404 {

		return errors.New("Servidor apagado o no disponible")

	}

	return nil

}

func menu_modelos(modelos_disponibles []string) (string, error) {

	ia_modelo, menuerr := menu.CrearMenu().
		SetOpciones(modelos_disponibles).
		SetPaginar(true).
		Desplegar()

	if menuerr != nil {

		return "", menuerr
	}

	return ia_modelo, nil
}

func main() {

	if conserr != nil {
		utilidades.Error(fmt.Sprintf("Problema al habilitar ansi: %v\n", conserr))
		return
	}

	flag.Parse()

	Host := *host_selec
	Puerto := *puerto_selec
	Ctx := *ctx // el nivel de memoria de trabajo que puede maneja el LLM
	Temp := *temp
	Timeout := time.Duration(*timeout)
	Out := *Output
	Ka := *Keep_alive_min * 60 //conversion de min a seg

	var url = fmt.Sprintf("http://%s:%d/api", Host, Puerto)

	instalado := utilidades.Ollama_instalado()

	if !instalado {

		utilidades.Advertencia("Ollama no fue encontrado en las variables de entorno")
		time.Sleep(time.Second * utilidades.TIEMPO_PAUSA)
	}

	if err := checkear_status(url, Timeout); err != nil {

		utilidades.Logueo_simple(err)
		return

	}

	modelos_disponibles := listar_modelos_disponibles(url)

	if utilidades.Slice_vacio(modelos_disponibles) {

		utilidades.Advertencia(`No hay modelos disponibles instalados actualmente, usa el comando "ollama pull (modelo)" para descargarlos`)
		time.Sleep(time.Second * utilidades.TIEMPO_PAUSA)
		return
	}

	// flujo del programa
	var opcion_salir string = fmt.Sprintf("%s[Salir]%s", utilidades.ANIL, utilidades.RESET)

	opciones_modelos := []string{opcion_salir}

	opciones_modelos = append(opciones_modelos, modelos_disponibles...)

	fmt.Print(utilidades.ALTERNATE)

	fmt.Print(utilidades.HOME)

	go notificacion_salir()

	for {
		menu.Logo()
		//TODO: si el usuario tiene muchos modelos se puede buguear visualmente, quiza deba corregir eso
		Opcion_modelo, menuerr := menu_modelos(opciones_modelos)

		if menuerr != nil {

			utilidades.Error(menuerr)
			utilidades.Info("visitar https://ollama.com/search para mas info")
			time.Sleep(time.Second * utilidades.TIEMPO_PAUSA)
			return

		}

		if Opcion_modelo == opcion_salir {
			utilidades.Salir()
		}

		box := utilidades.Box_info{
			Modelo:      Opcion_modelo,
			Sistema_op:  runtime.GOOS,
			Temperatura: Temp,
			Ctx:         Ctx,
			Host:        Host,
			Puerto:      Puerto,
			Archivo:     Out,
			Keep_alive:  Ka,
		}

		if err := iniciar_prompts(url, box); err != nil {

			utilidades.Logueo_simple(err)

		}

		utilidades.Limpieza_rapida()
	}
}
