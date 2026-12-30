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

type LayerProcessor struct {
javaDesktopSelf any

    CommonStrings *CommonStrings
    LayerManager ILayerManager
}

// Implements LayerProcessorInterface

// The Java class LayerProcessor has subclasses so its variables are this interface
type ILayerProcessor interface {
    LayerProcessor_() *LayerProcessor
    ProcessAt(allBinaryLayerManager IAllBinaryLayerManager, layerInterface IAllBinaryLayer, index int)
    IsProcessorLayer(layerInterface IAllBinaryLayer) bool
    GetLayerManager() ILayerManager
    Process(allBinaryLayerManager IAllBinaryLayerManager)
}

func (this *LayerProcessor) LayerProcessor_() *LayerProcessor {
    return this
}


func (this *LayerProcessor) initFields() {
    this.CommonStrings = CommonStrings_GetInstance()
    
}


func NewLayerProcessor(layerManager ILayerManager) *LayerProcessor {
layerManager = JavaDesktopDynamic(layerManager)

javaObject := new(LayerProcessor)
 return JavaInit_NewLayerProcessor(javaObject, javaObject, layerManager) }
func JavaInit_NewLayerProcessor(this *LayerProcessor, javaSelf any, layerManager ILayerManager) *LayerProcessor {
this.javaDesktopSelf = javaSelf

layerManager = JavaDesktopDynamic(layerManager)

    
    this.initFields()
        this.LayerManager = layerManager
    return this
}


// throws Exception
func (this *LayerProcessor) ProcessAt(allBinaryLayerManager IAllBinaryLayerManager, layerInterface IAllBinaryLayer, index int) {
allBinaryLayerManager = JavaDesktopDynamic(allBinaryLayerManager)

layerInterface = JavaDesktopDynamic(layerInterface)

        panic(errors.New(JavaDesktopString(this.CommonStrings.NOT_IMPLEMENTED)))
}


// throws Exception
func (this *LayerProcessor) IsProcessorLayer(layerInterface IAllBinaryLayer) bool {
layerInterface = JavaDesktopDynamic(layerInterface)

        panic(errors.New(JavaDesktopString(this.CommonStrings.NOT_IMPLEMENTED)))
}


func (this *LayerProcessor) GetLayerManager() ILayerManager {
        return this.LayerManager
}


// throws Exception
func (this *LayerProcessor) Process(allBinaryLayerManager IAllBinaryLayerManager) {
allBinaryLayerManager = JavaDesktopDynamic(allBinaryLayerManager)

        var layerManager ILayerManager = this.GetLayerManager(); _ = layerManager
        var size int = layerManager.GetSize(); _ = size
        for index := int(0); index < size; index++ {
            JavaDesktopDynamic[ILayerProcessor](this).ProcessAt(allBinaryLayerManager, func() IAllBinaryLayer { value := any(layerManager.GetLayerAt(index)); if value == nil { var zero IAllBinaryLayer; return zero }; return value.(IAllBinaryLayer) }(), index)
        }
}


func (this *LayerProcessor) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *LayerProcessor) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
