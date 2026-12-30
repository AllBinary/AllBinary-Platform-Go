/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2025 AllBinary 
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

package ag
// GoLazyPackageConverter: moved to the ag Go package (uses ag classes)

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
    . "org/allbinary"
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
var _ = Java_Equals

type NullRTSLayer struct {
    NullPathFindingLayer
}

// Implements RTSPlayerLayerInterface

var NullRTSLayer_NULL_RTS_LAYER *NullRTSLayer 

func NewNullRTSLayer() *NullRTSLayer {
javaObject := new(NullRTSLayer)
 return JavaInit_NewNullRTSLayer(javaObject, javaObject) }
func JavaInit_NewNullRTSLayer(this *NullRTSLayer, javaSelf any) *NullRTSLayer {
NullRTSLayer_EnsureInitialized()

    
    JavaInit_NewNullPathFindingLayer(&this.NullPathFindingLayer, javaSelf)
    return this
}


func (this *NullRTSLayer) GetName() string {
        panic(errors.New(fmt.Sprint()))
}


// throws Exception
func (this *NullRTSLayer) ProcessInput(layerManager IAllBinaryLayerManager) {
layerManager = JavaDesktopDynamic(layerManager)

        panic(errors.New(fmt.Sprint()))
}


func (this *NullRTSLayer) InitInputProcessors() {
        panic(errors.New(fmt.Sprint()))
}


func (this *NullRTSLayer) GetGameNotificationHud() IGameNotificationHud {
        panic(errors.New(fmt.Sprint()))
}


func (this *NullRTSLayer) GetCurrentScrollSelectionForm() IScrollSelectionForm {
        panic(errors.New(fmt.Sprint()))
}


func (this *NullRTSLayer) SetCurrentScrollSelectionForm(currentScrollSelectionForm IScrollSelectionForm) {
currentScrollSelectionForm = JavaDesktopDynamic(currentScrollSelectionForm)

        panic(errors.New(fmt.Sprint()))
}


func (this *NullRTSLayer) GetBuildingScrollSelectionForm() IScrollSelectionForm {
        panic(errors.New(fmt.Sprint()))
}


func (this *NullRTSLayer) GetPlayerGameInput() IPlayerGameInput {
        panic(errors.New(fmt.Sprint()))
}


func (this *NullRTSLayer) OnEvent(eventObject IAllBinaryEventObject) {
eventObject = JavaDesktopDynamic(eventObject)

        panic(errors.New(fmt.Sprint()))
}


// throws Exception
func (this *NullRTSLayer) OnDestroyed(destroyedEvent *DestroyedEvent) {
        panic(errors.New(fmt.Sprint()))
}


// throws Exception
func (this *NullRTSLayer) ProcessTick(allBinaryLayerManager IAllBinaryLayerManager) {
allBinaryLayerManager = JavaDesktopDynamic(allBinaryLayerManager)

        panic(errors.New(fmt.Sprint()))
}


func (this *NullRTSLayer) GetCapital() ICapital {
        panic(errors.New(fmt.Sprint()))
}


func (this *NullRTSLayer) GetRTSFormInput() IRTSFormInput {
        return NullRTSFormInputFactory_GetInstance()
}


func (this *NullRTSLayer) Add(sound ISound) {
sound = JavaDesktopDynamic(sound)

        panic(errors.New(fmt.Sprint()))
}


func (this *NullRTSLayer) GetPlayerOwnedRTSLayers() IPlayerOwnedRTSLayers {
        panic(errors.New(fmt.Sprint()))
}


func (this *NullRTSLayer) ImplmentsArtificialIntelligenceCompositeInterface() bool {
        panic(errors.New(fmt.Sprint()))
}

var NullRTSLayer_classInit JavaClassInit
func NullRTSLayer_EnsureInitialized() {
NullRTSLayer_classInit.Ensure(func() {
NullRTSLayer_NULL_RTS_LAYER = NewNullRTSLayer()
})
}
func NullRTSLayer_NULL_RTS_LAYER_Access() **NullRTSLayer { NullRTSLayer_EnsureInitialized(); return &NullRTSLayer_NULL_RTS_LAYER }
