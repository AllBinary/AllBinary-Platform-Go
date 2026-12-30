/*
 *
 * AllBinary Open License Version 1
 * Copyright (c) 2011 AllBinary
 * 
 * By agreeing to this license you and any business entity you represent are
 * legally bound to the AllBinary Open License Version 1 legal agreement.
 * 
 * You may obtain the AllBinary Open License Version 1 legal agreement from
 * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
 * 
 * Created By: Travis Berthelot
 *  
 */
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

type GameInputLayerProcessor struct {
    LayerProcessor
}



func NewGameInputLayerProcessor() *GameInputLayerProcessor {
javaObject := new(GameInputLayerProcessor)
 return JavaInit_NewGameInputLayerProcessor(javaObject, javaObject) }
func JavaInit_NewGameInputLayerProcessor(this *GameInputLayerProcessor, javaSelf any) *GameInputLayerProcessor {
    
        JavaInit_NewLayerProcessor(&this.LayerProcessor, javaSelf, NewGameInputLayerManager())
    return this
}


// throws Exception
func (this *GameInputLayerProcessor) ProcessAt(allBinaryLayerManager IAllBinaryLayerManager, layerInterface IAllBinaryLayer, index int) {
allBinaryLayerManager = JavaDesktopDynamic(allBinaryLayerManager)

layerInterface = JavaDesktopDynamic(layerInterface)

        var gameInputInterface GameInputInterface = func() GameInputInterface { value := any(layerInterface); if value == nil { var zero GameInputInterface; return zero }; return value.(GameInputInterface) }(); _ = gameInputInterface
        gameInputInterface.ProcessInput(allBinaryLayerManager)
}


func (this *GameInputLayerProcessor) IsProcessorLayer(layerInterface IAllBinaryLayer) bool {
layerInterface = JavaDesktopDynamic(layerInterface)

        if layerInterface.ImplmentsGameInputInterface() {
            return true
        } else {
            return false
        }
    panic("unreachable")
}

