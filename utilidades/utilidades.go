package utilidades

import (
	_ "embed"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/pterm/pterm"
	"golang.org/x/term"
)

const (
	TIEMPO_PAUSA    = 4
	AMARILLO        = "\033[0;33m"
	RESET           = "\033[0m"
	VIOLETA         = "\033[38;2;146;68;219m"
	GRIS_AZUL       = "\033[38;2;90;112;176m"
	FONDO_BLANCO    = "\033[47m"
	AZUL_OSCURO     = "\033[38;2;116;116;247m"
	FONDO_VERDE     = "\033[48;2;46;166;66m"
	NEGRO_BLANCO    = "\033[107;30m"
	HOME            = "\033[H"
	BORRADO         = "\033[2J"
	ALTERNATE       = "\033[?1049h"
	ALTERNATE_RESET = "\033[?1049l"
	ROJO_BRILLANTE  = "\033[91m"
	VERDE_BRILLANTE = "\033[92m"
	ANIL            = "\033[48;2;43;43;69m"
	CLIPBOARD       = "\x1b]52;c;%s\x1b\\"
)

const (
	OCULTAR_CURSOR = "\033[?25l"
	MOSTRAR_CURSOR = "\033[?25h"
	RETROCESO      = "\033[F"

	VERSION = "V1.2.1"
)

const (
	KEY_ARRIBA = 65
	KEY_ABAJO  = 66
	KEY_DER    = 67
	KEY_IZQ    = 68
	ENTER      = 13
)

const CONTENT_TYPE = "application/json"

var (
	// se adapta al color de la terminal
	oscuros  = lipgloss.AdaptiveColor{Light: "#000000", Dark: "#383838"}
	claros   = lipgloss.AdaptiveColor{Light: "#b9b9b9", Dark: "#ffffff"}
	violetas = lipgloss.AdaptiveColor{Light: "#2B2B45", Dark: "#434368"}
	azules   = lipgloss.AdaptiveColor{Light: "#404f7f", Dark: "#6f80bc"}
	verdes   = lipgloss.AdaptiveColor{Light: "#1dcb5a", Dark: "#1dcb5a"}
)

var (
	Stdin_fd  = int(os.Stdin.Fd())
	Stdout_fd = int(os.Stdout.Fd())
	box       = pterm.DefaultBox.WithVerticalString("│")
)

func KeepAliveASeg(ka int) int {

	var keep_alive int

	if ka > 0 {

		keep_alive = ka * 60

	} else {

		keep_alive = ka

	}

	return keep_alive

}

func Centrar(texto string) {

	pterm.DefaultCenter.Println(texto)

}

func OllamaInstalado() bool {

	/*
		con esta funcion miro si Ollama esta en las variables de entorno del sistema

	*/

	ollama, err := exec.LookPath("Ollama")

	return err == nil || ollama != ""

}

func Salir() {

	fmt.Print(ALTERNATE_RESET)
	fmt.Print(MOSTRAR_CURSOR)

	os.Exit(0)

}

func FormatearMarkdown(tiempo, prompt, modelo, respuesta_raw string, render *glamour.TermRenderer) (string, error) {

	md, err := render.Render(fmt.Sprint( // evito inyecciones de placeholders
		tiempo,
		"**[USUARIO]**:",
		"\n"+prompt,
		"\n\n",
		fmt.Sprintf("# LLM (%s):\n", modelo),
		respuesta_raw,
	))

	return md, err
}

func CrearNuevoRender(coordx int) (*glamour.TermRenderer, error) {

	return glamour.NewTermRenderer(
		glamour.WithWordWrap(coordx-2), glamour.WithStylesFromJSONBytes(Estilos))

}

func ImprimirMarkdown(tiempo, prompt, modelo, respuesta_raw string) error {

	x, y, termerr := term.GetSize(Stdout_fd)

	if termerr != nil {

		return termerr
	}

	render, termerr := CrearNuevoRender(x)

	if termerr != nil {

		return termerr
	}

	md, err := FormatearMarkdown(tiempo, prompt, modelo, respuesta_raw, render)

	if err != nil {
		return err
	}

	scroll := CrearScroll(y).
		Renderizar(md).
		SetTextoClipboard([]byte(respuesta_raw)).
		SetClipboard(true)

	if err := scroll.Iniciar(); err != nil {

		return err
	}

	return nil
}

func LimpiezaRapida() {

	fmt.Print(BORRADO)
	fmt.Print(HOME)

}

func LogueoSimple(mensaje any) {
	Error(mensaje)
	time.Sleep(time.Second * TIEMPO_PAUSA)

}

func EliminarRepetidos(elementos []string) []string {

	copia := []string{}

	for _, el := range elementos {

		if slices.Contains(copia, el) {
			continue
		}

		copia = append(copia, el)

	}

	return copia

}

func FormatoStringBox(cuerpo map[string]string) []string {

	var retorno []string

	for clave, valor := range cuerpo {

		elemento := VIOLETA + clave + RESET + " : " + valor

		retorno = append(retorno, elemento)

	}

	return retorno

}

func ArchivoPrompt(rutas []string) (Prompt_archivo, error) {

	/*
		funcion que lee archivos de texto plano como .txt, .md y los transforma en un string
		el cual se inyecta en el prompt para darle al modelo contexto de los archivos

	*/

	for _, r := range rutas { // analogo a la lectura de imagenes

		if !ArchivoTextoPlanoUtf8(r) {

			return Prompt_archivo{}, errors.New("se agrego un archivo invalido")
		}

	}

	var prompt string
	var archivos []string

	for _, ruta := range rutas {

		ruta = filepath.Clean(ruta)

		archivos = append(archivos, ruta)

		vacio := fmt.Sprintf("file: [ %s ]\n\n**empty**\n\n", ruta) //lo escribo en ingles para que la ia lo tome como prompt independientemente del idioma
		// el ingles es el idioma base

		archivo, archerr := os.Open(ruta)

		if archerr != nil {

			prompt += vacio
			continue
		}

		defer archivo.Close()

		contenido, conterr := io.ReadAll(archivo)

		if conterr != nil {

			prompt += vacio
			continue
		}

		prompt += fmt.Sprintf("file: [ %s ]", ruta) + fmt.Sprint("\n\n", strings.TrimSpace(string(contenido)), "\n\n")
	}

	return Prompt_archivo{Prompt: prompt, Archivos: archivos}, nil

}

func StringVacio(str string) bool {

	for _, c := range str {

		if !slices.Contains([]rune{' ', '\n', '\t', '\r'}, c) {

			return false
		}

	}

	return true

}

func InputMultilinea(input string) string {
	fmt.Print("\n")
	var valor string

	ejemplos := []string{
		"¿como era la vida en los 90s?",
		"comenzar a escribir ...",
		"¿hasta donde llega la inteligencia humana?",
		"¿por que programar es genial?",
		"¿como nacio internet?",
	}

	seleccion := ejemplos[rand.Intn(len(ejemplos))]

	base := huh.ThemeBase()

	base.Focused.Title = base.Focused.Title.Foreground(oscuros).Background(claros)
	base.Focused.TextInput.Cursor = base.Focused.Title.Foreground(violetas)
	base.Focused.Description = base.Focused.Description.Foreground(azules)
	base.Focused.Base = base.Focused.Base.BorderForeground(verdes)

	i := huh.NewText()
	i.Title(input)
	i.WithTheme(base)
	i.Placeholder(seleccion)
	i.Value(&valor)
	i.ExternalEditor(false)

	k := huh.KeyMap{

		Text: huh.TextKeyMap{
			Submit:  key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "enviar mensaje")),
			NewLine: key.NewBinding(key.WithKeys("alt+enter", "ctrl+j"), key.WithHelp("alt+enter / ctrl+j", "nueva linea")),
		},
	}

	f := huh.NewForm(huh.NewGroup(i)).WithKeyMap(&k)

	f.Run()

	return strings.TrimSpace(valor)

}

//go:embed estilo.json
var Estilos []byte

func crearSelector(dir_actual string) *huh.FilePicker {

	dir := huh.NewFilePicker()
	dir.Picking(true)
	dir.ShowSize(false)
	dir.ShowSize(true)
	dir.ShowHidden(true)
	dir.ShowPermissions(false)
	dir.DirAllowed(true)
	dir.CurrentDirectory(dir_actual)
	dir.Height(10)

	tema := huh.ThemeBase()

	tema.Focused.File = tema.Focused.File.Foreground(claros)
	tema.Focused.File = tema.Focused.File.Background(violetas)
	tema.Focused.Base = tema.Focused.Base.BorderForeground(verdes)

	dir.WithTheme(tema)

	return dir
}

func AbrirSelectorArchivos() ([]string, error) {

	// espera un mensaje para el input y se devuelve la salida en formato de lista de strings
	//para ser procesado por la ia (envio de archivos como texto plano , imagenes, etc)

	var arch_list = []string{}
	fmt.Print("\n")

	dir_actual, err := os.Getwd()

	if err != nil {

		return arch_list, err
	}

	for {

		dir := crearSelector(dir_actual)

		if err := dir.Run(); err != nil {

			return arch_list, err

		}

		arch_actual := fmt.Sprintf("%v", dir.GetValue())

		if StringVacio(arch_actual) {

			break
		}

		dir_actual = filepath.Dir(arch_actual)

		arch_list = append(arch_list, arch_actual)

	}

	return EliminarRepetidos(arch_list), err

}

func ImagenBase64(rutas ...string) ([]string, error) {

	var bases []string

	for _, r := range rutas { // evito que se lean archivos que luego no se usarian en caso de un error
		// por eso primero verifico que todos los archivos sean validos y luego leo todo junto (hago doble lectura)

		if !ArchivoImg(r) {

			return bases, errors.New("se encontraron archivos seleccionados que no son imagenes")

		}

	}

	for _, ruta := range rutas {

		img, imgerr := os.Open(ruta)

		if imgerr != nil {

			return bases, imgerr
		}

		defer img.Close()

		data, dataerr := io.ReadAll(img)

		if dataerr != nil {
			return bases, dataerr
		}

		base := base64.StdEncoding.EncodeToString(data)

		bases = append(bases, base)
	}

	return bases, nil

}

func TiempoActual() string {

	t := time.Now()
	hora, min, seg := t.Clock()

	return fmt.Sprintf("[%d:%d:%d]", hora, min, seg)

}

func FechaHora() string {

	t := time.Now()
	a, m, d := t.Date()
	tiempo := TiempoActual()
	dia := t.Weekday().String()

	return fmt.Sprintf("%s %d %s %d\t%s", dia, d, m, a, tiempo)

}

func SepararLista(lista []string, limite int) [][]string {

	var elementos [][]string

	var inicio int
	incremento := limite

	if limite <= 0 { // sin esto, si el limite es cero o negativo puede saturar la memoria

		return elementos

	}

	largo := len(lista)

	for largo > limite {

		elementos = append(elementos, lista[inicio:limite])
		inicio = limite
		limite += incremento

	}

	elementos = append(elementos, lista[inicio:])

	return elementos

}

// para testing: compara dos listas de listas de string
func SlicesIguales(sl1, sl2 [][]string) bool {

	var i int
	tam1 := len(sl1)
	tam2 := len(sl2)

	if tam1 != tam2 {
		return false
	}

	for i < tam1 {

		if !slices.Equal(sl1[i], sl2[i]) {

			return false
		}

		i++
	}

	return true

}

func Max(l []string) int {

	var maximo int

	for _, el := range l {

		largo := len(el)

		if largo > maximo {

			maximo = largo

		}
	}

	return maximo

}

// evitamos que la lista contenga elementos mal formateados, como strings vacios
func LimpiarListas(l []string) []string {

	var copia []string

	for _, v := range l {

		if !StringVacio(v) {

			copia = append(copia, v)

		}

	}

	return copia

}

func MostrarArchivos(l []string) {

	if SliceVacio(l) {

		return

	}

	var archivos string

	fmt.Printf("%s\n\n(*) Archivos adjuntos:\n\n%s", AZUL_OSCURO, RESET)

	for _, ruta := range l {

		archivos += fmt.Sprintf("● %s\n", filepath.Base(ruta))

	}

	fmt.Println(box.WithHorizontalPadding(10).
		WithVerticalPadding(1).
		Sprint(archivos))

}

// se lo considera vacio si los elementos que lo componen son considerados strings vacios
func SliceVacio(sl []string) bool {

	for _, el := range sl {

		if !StringVacio(el) {

			return false

		}

	}

	return true

}

// lee una fraccion del archivo para examinar el tipo de informacion que contiene (primeros 100 bytes)
func leerFraccionBytes(dir string) ([]byte, error) {

	arch, err := os.Open(dir)

	if err != nil {

		return []byte{}, err

	}
	defer arch.Close()

	buffer := make([]byte, 100) // esto provoca que no se desborde la memoria en caso de que el archivo sea enorme

	n, err := arch.Read(buffer)

	if err != nil {

		return []byte{}, err
	}

	return buffer[:n], nil
}

func TipoArchivo(tipo string, data []byte) bool { // funcion publica para testing

	return strings.Contains(http.DetectContentType(data), strings.ToLower(tipo))

}

func ArchivoTextoPlanoUtf8(dir string) bool {

	data, err := leerFraccionBytes(dir)

	if err != nil {

		return false
	}

	return TipoArchivo("utf-8", data)

}

func ArchivoImg(dir string) bool {

	data, err := leerFraccionBytes(dir)

	if err != nil {

		return false
	}

	return TipoArchivo("image", data)

}

func MoverCursor(col, filas int, str string) {

	fmt.Printf("\033[%d;%dH%s", filas, col, str)

}

func SetearClipboard(msg []byte) {

	fmt.Printf(CLIPBOARD, base64.StdEncoding.EncodeToString(msg))

}
