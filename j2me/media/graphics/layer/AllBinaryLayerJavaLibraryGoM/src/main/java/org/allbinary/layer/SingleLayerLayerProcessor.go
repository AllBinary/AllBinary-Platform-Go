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

type SingleLayerLayerProcessor struct {
    LayerProcessor
}



func NewSingleLayerLayerProcessor() *SingleLayerLayerProcessor {
javaObject := new(SingleLayerLayerProcessor)
 return JavaInit_NewSingleLayerLayerProcessor(javaObject, javaObject) }
func JavaInit_NewSingleLayerLayerProcessor(this *SingleLayerLayerProcessor, javaSelf any) *SingleLayerLayerProcessor {
    
        JavaInit_NewLayerProcessor(&this.LayerProcessor, javaSelf, NewSingleLayerLayerManager())
    return this
}


// throws Exception
func (this *SingleLayerLayerProcessor) Process(allBinaryLayerManager IAllBinaryLayerManager) {
allBinaryLayerManager = JavaDesktopDynamic(allBinaryLayerManager)

        var layerManager ILayerManager = this.GetLayerManager(); _ = layerManager
        JavaDesktopDynamic[ILayerProcessor](this).ProcessAt(allBinaryLayerManager, func() IAllBinaryLayer { value := any(layerManager.GetLayerAt(0)); if value == nil { var zero IAllBinaryLayer; return zero }; return value.(IAllBinaryLayer) }(), 0)
}

