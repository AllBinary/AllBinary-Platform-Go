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

type TickableLayerProcessor struct {
    LayerProcessor
}



func NewTickableLayerProcessor() *TickableLayerProcessor {
    this := &TickableLayerProcessor{}
        this.LayerProcessor = *NewLayerProcessor(NewTickableLayerManager())
    return this
}


// throws Exception
func (this *TickableLayerProcessor) ProcessAt(allBinaryLayerManager IAllBinaryLayerManager, layerInterface IAllBinaryLayer, index int) {
        var tickableInterface TickableInterface = func() TickableInterface { value := any(layerInterface); if value == nil { var zero TickableInterface; return zero }; return value.(TickableInterface) }(); _ = tickableInterface
        tickableInterface.ProcessTick(allBinaryLayerManager)
}


func (this *TickableLayerProcessor) IsProcessorLayer(layerInterface IAllBinaryLayer) bool {
        if layerInterface.ImplmentsTickableInterface() {
            return true
        } else {
            return false
        }
    panic("unreachable")
}

