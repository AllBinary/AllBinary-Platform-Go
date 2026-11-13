// Generated Code Do Not Modify

package allbinary

import (
    "errors"
    "fmt"
    "math"
    "math/rand"
    "os"
    "reflect"
    "runtime"
    "strconv"
    "strings"
    "time"
    "unicode"
)

var _ = errors.New
var _ = fmt.Sprint
var _ = math.Abs
var _ = rand.Float64
var _ = os.Exit
var _ = reflect.TypeOf
var _ = runtime.GC
var _ = strconv.Itoa
var _ = strings.Contains
var _ = time.Now
var _ = unicode.IsDigit

type MultiPlayerGameFeatureFactory struct {
}

var MultiPlayerGameFeatureFactory_Instance *MultiPlayerGameFeatureFactory = NewMultiPlayerGameFeatureFactory()


func MultiPlayerGameFeatureFactory_GetInstance() *MultiPlayerGameFeatureFactory {
        return MultiPlayerGameFeatureFactory_Instance
}


func NewMultiPlayerGameFeatureFactory() *MultiPlayerGameFeatureFactory {
    this := &MultiPlayerGameFeatureFactory{}
    return this
}


func (this *MultiPlayerGameFeatureFactory) AddCommands(anyType any) {
        var gameCommandsFactory *GameCommandsFactory = GameCommandsFactory_GetInstance(); _ = gameCommandsFactory
        var canvas ICanvas = func() ICanvas { value := any(anyType); if value == nil { var zero ICanvas; return zero }; return value.(ICanvas) }(); _ = canvas
        canvas.AddCommand(gameCommandsFactory.QUIT_COMMAND)
}

