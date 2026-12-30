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

type OptimizedGameInputLayerProcessorForCollidableLayer struct {
    LayerProcessor
}



func NewOptimizedGameInputLayerProcessorForCollidableLayer() *OptimizedGameInputLayerProcessorForCollidableLayer {
javaObject := new(OptimizedGameInputLayerProcessorForCollidableLayer)
 return JavaInit_NewOptimizedGameInputLayerProcessorForCollidableLayer(javaObject, javaObject) }
func JavaInit_NewOptimizedGameInputLayerProcessorForCollidableLayer(this *OptimizedGameInputLayerProcessorForCollidableLayer, javaSelf any) *OptimizedGameInputLayerProcessorForCollidableLayer {
    
        JavaInit_NewLayerProcessor(&this.LayerProcessor, javaSelf, NewOptimizedGameInputLayerManager())
    return this
}


// throws Exception
func (this *OptimizedGameInputLayerProcessorForCollidableLayer) ProcessAt(allBinaryLayerManager IAllBinaryLayerManager, layerInterface IAllBinaryLayer, index int) {
allBinaryLayerManager = JavaDesktopDynamic(allBinaryLayerManager)

layerInterface = JavaDesktopDynamic(layerInterface)

        var gameInputInterface IAllBinaryGameLayer = func() IAllBinaryGameLayer { value := any(layerInterface); if value == nil { var zero IAllBinaryGameLayer; return zero }; return value.(IAllBinaryGameLayer) }(); _ = gameInputInterface
        gameInputInterface.ProcessInput(allBinaryLayerManager)
}


func (this *OptimizedGameInputLayerProcessorForCollidableLayer) IsProcessorLayer(layerInterface IAllBinaryLayer) bool {
layerInterface = JavaDesktopDynamic(layerInterface)

        if layerInterface.ImplmentsGameInputInterface() {
            return true
        } else {
            return false
        }
    panic("unreachable")
}
