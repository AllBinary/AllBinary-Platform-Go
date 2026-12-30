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

type DropLayerProcessor struct {
    BasicLayerProcessor
}

var DropLayerProcessor_LAYER_PROCESSOR IBasicLayerProcessor 


func NewDropLayerProcessor() *DropLayerProcessor {
javaObject := new(DropLayerProcessor)
 return JavaInit_NewDropLayerProcessor(javaObject, javaObject) }
func JavaInit_NewDropLayerProcessor(this *DropLayerProcessor, javaSelf any) *DropLayerProcessor {
DropLayerProcessor_EnsureInitialized()

    
    JavaInit_NewBasicLayerProcessor(&this.BasicLayerProcessor, javaSelf)
    return this
}


func DropLayerProcessor_GetInstance() IBasicLayerProcessor {
DropLayerProcessor_EnsureInitialized()

        return (*DropLayerProcessor_LAYER_PROCESSOR_Access())
}


// throws Exception
func (this *DropLayerProcessor) Process(allBinaryLayerManager IAllBinaryLayerManager) {
allBinaryLayerManager = JavaDesktopDynamic(allBinaryLayerManager)

        var list IBasicArrayList = this.GetList(); _ = list
        var size int = list.Size(); _ = size
        var layerInterface IAllBinaryLayer; _ = layerInterface
        var dropLayerInterface DropLayerInterface; _ = dropLayerInterface
        for index := int(0); index < size; index++ {
            layerInterface = func() IAllBinaryLayer { value := any(list.BasicArrayList_().ObjectArray[index]); if value == nil { var zero IAllBinaryLayer; return zero }; return value.(IAllBinaryLayer) }()
            dropLayerInterface = func() DropLayerInterface { value := any(layerInterface); if value == nil { var zero DropLayerInterface; return zero }; return value.(DropLayerInterface) }()
            layerInterface = func() IAllBinaryLayer { value := any(dropLayerInterface.GetDroppedLayer()); if value == nil { var zero IAllBinaryLayer; return zero }; return value.(IAllBinaryLayer) }()
            allBinaryLayerManager.Append(layerInterface)
        }
        list.Clear()
}

var DropLayerProcessor_classInit JavaClassInit
func DropLayerProcessor_EnsureInitialized() {
DropLayerProcessor_classInit.Ensure(func() {
DropLayerProcessor_LAYER_PROCESSOR = NewDropLayerProcessor()
})
}
func DropLayerProcessor_LAYER_PROCESSOR_Access() *IBasicLayerProcessor { DropLayerProcessor_EnsureInitialized(); return &DropLayerProcessor_LAYER_PROCESSOR }
