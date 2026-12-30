/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2003 AllBinary 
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

type NullRTSGameLayerPositionFinder struct {
}

// Implements LayerPositionFinderInterface

var NullRTSGameLayerPositionFinder_Instance *NullRTSGameLayerPositionFinder 


func NullRTSGameLayerPositionFinder_GetInstance() *NullRTSGameLayerPositionFinder {
NullRTSGameLayerPositionFinder_EnsureInitialized()

        return (*NullRTSGameLayerPositionFinder_Instance_Access())
}


func NewNullRTSGameLayerPositionFinder() *NullRTSGameLayerPositionFinder {
javaObject := new(NullRTSGameLayerPositionFinder)
 return JavaInit_NewNullRTSGameLayerPositionFinder(javaObject, javaObject) }
func JavaInit_NewNullRTSGameLayerPositionFinder(this *NullRTSGameLayerPositionFinder, javaSelf any) *NullRTSGameLayerPositionFinder {
NullRTSGameLayerPositionFinder_EnsureInitialized()

    
    return this
}


func (this *NullRTSGameLayerPositionFinder) GetLayerInterface(geographicMapCellPosition IGeographicMapCellPosition) IAllBinaryLayer {
geographicMapCellPosition = JavaDesktopDynamic(geographicMapCellPosition)

        var layerInterface IAllBinaryLayer = DropCellPositionHistory_GetInstance().GetLayerInterface(geographicMapCellPosition); _ = layerInterface
        return layerInterface
}

var NullRTSGameLayerPositionFinder_classInit JavaClassInit
func NullRTSGameLayerPositionFinder_EnsureInitialized() {
NullRTSGameLayerPositionFinder_classInit.Ensure(func() {
NullRTSGameLayerPositionFinder_Instance = NewNullRTSGameLayerPositionFinder()
})
}
func NullRTSGameLayerPositionFinder_Instance_Access() **NullRTSGameLayerPositionFinder { NullRTSGameLayerPositionFinder_EnsureInitialized(); return &NullRTSGameLayerPositionFinder_Instance }
