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

type RaceTrackAdjacentDropLayerFactory struct {
    List IBasicArrayList
    BasicArrayListUtil *BasicArrayListUtil
}

var RaceTrackAdjacentDropLayerFactory_DROP_LAYER_FACTORY *RaceTrackAdjacentDropLayerFactory 

func (this *RaceTrackAdjacentDropLayerFactory) initFields() {
    this.List = NewBasicArrayListD()
    this.BasicArrayListUtil = BasicArrayListUtil_GetInstance()
}


func NewRaceTrackAdjacentDropLayerFactory() *RaceTrackAdjacentDropLayerFactory {
javaObject := new(RaceTrackAdjacentDropLayerFactory)
 return JavaInit_NewRaceTrackAdjacentDropLayerFactory(javaObject, javaObject) }
func JavaInit_NewRaceTrackAdjacentDropLayerFactory(this *RaceTrackAdjacentDropLayerFactory, javaSelf any) *RaceTrackAdjacentDropLayerFactory {
RaceTrackAdjacentDropLayerFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func (this *RaceTrackAdjacentDropLayerFactory) Clear() {
        this.List.Clear()
}


func RaceTrackAdjacentDropLayerFactory_GetInstance() *RaceTrackAdjacentDropLayerFactory {
RaceTrackAdjacentDropLayerFactory_EnsureInitialized()

        return (*RaceTrackAdjacentDropLayerFactory_DROP_LAYER_FACTORY_Access())
}


func (this *RaceTrackAdjacentDropLayerFactory) GetSize() int {
        return this.List.Size()
}


func (this *RaceTrackAdjacentDropLayerFactory) GetRandomInstance() LayerInterfaceFactoryInterface {
        return func() LayerInterfaceFactoryInterface { value := any(this.BasicArrayListUtil.GetRandom(this.List)); if value == nil { var zero LayerInterfaceFactoryInterface; return zero }; return value.(LayerInterfaceFactoryInterface) }()
}


func (this *RaceTrackAdjacentDropLayerFactory) Add(layerInterfaceFactoryInterface LayerInterfaceFactoryInterface) {
layerInterfaceFactoryInterface = JavaDesktopDynamic(layerInterfaceFactoryInterface)

        this.List.Add(layerInterfaceFactoryInterface)
}

var RaceTrackAdjacentDropLayerFactory_classInit JavaClassInit
func RaceTrackAdjacentDropLayerFactory_EnsureInitialized() {
RaceTrackAdjacentDropLayerFactory_classInit.Ensure(func() {
RaceTrackAdjacentDropLayerFactory_DROP_LAYER_FACTORY = NewRaceTrackAdjacentDropLayerFactory()
})
}
func RaceTrackAdjacentDropLayerFactory_DROP_LAYER_FACTORY_Access() **RaceTrackAdjacentDropLayerFactory { RaceTrackAdjacentDropLayerFactory_EnsureInitialized(); return &RaceTrackAdjacentDropLayerFactory_DROP_LAYER_FACTORY }
