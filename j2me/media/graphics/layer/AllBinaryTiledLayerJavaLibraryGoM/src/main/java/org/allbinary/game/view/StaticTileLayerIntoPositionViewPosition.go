/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2006 AllBinary 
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

type StaticTileLayerIntoPositionViewPosition struct {
    ViewPosition
}

var StaticTileLayerIntoPositionViewPosition_TiledLayer ILayer 
var StaticTileLayerIntoPositionViewPosition_Layer IAllBinaryLayer 


func NewStaticTileLayerIntoPositionViewPosition() *StaticTileLayerIntoPositionViewPosition {
javaObject := new(StaticTileLayerIntoPositionViewPosition)
 return JavaInit_NewStaticTileLayerIntoPositionViewPosition(javaObject, javaObject) }
func JavaInit_NewStaticTileLayerIntoPositionViewPosition(this *StaticTileLayerIntoPositionViewPosition, javaSelf any) *StaticTileLayerIntoPositionViewPosition {
StaticTileLayerIntoPositionViewPosition_EnsureInitialized()

    
        JavaInit_NewViewPosition(&this.ViewPosition, javaSelf, 0, 0, 0)
    return this
}


func (this *StaticTileLayerIntoPositionViewPosition) GetX() int {
        return this.ViewPosition.GetX() - (*StaticTileLayerIntoPositionViewPosition_TiledLayer_Access()).GetXP()
}


func (this *StaticTileLayerIntoPositionViewPosition) GetY() int {
        return this.ViewPosition.GetY() - (*StaticTileLayerIntoPositionViewPosition_TiledLayer_Access()).GetYP()
}


func (this *StaticTileLayerIntoPositionViewPosition) GetZ() int {
        return this.ViewPosition.GetZ() - (*StaticTileLayerIntoPositionViewPosition_TiledLayer_Access()).GetZP()
}


func StaticTileLayerIntoPositionViewPosition_SetTiledLayer(tiledLayer IAllBinaryTiledLayer) {
tiledLayer = JavaDesktopDynamic(tiledLayer)

StaticTileLayerIntoPositionViewPosition_EnsureInitialized()

        (*StaticTileLayerIntoPositionViewPosition_TiledLayer_Access()) = tiledLayer
}

var StaticTileLayerIntoPositionViewPosition_classInit JavaClassInit
func StaticTileLayerIntoPositionViewPosition_EnsureInitialized() {
StaticTileLayerIntoPositionViewPosition_classInit.Ensure(func() {
StaticTileLayerIntoPositionViewPosition_TiledLayer = NullLayer_GetInstance()
StaticTileLayerIntoPositionViewPosition_Layer = (*AllBinaryLayer_NULL_ALLBINARY_LAYER_Access())
})
}
func StaticTileLayerIntoPositionViewPosition_TiledLayer_Access() *ILayer { StaticTileLayerIntoPositionViewPosition_EnsureInitialized(); return &StaticTileLayerIntoPositionViewPosition_TiledLayer }
func StaticTileLayerIntoPositionViewPosition_Layer_Access() *IAllBinaryLayer { StaticTileLayerIntoPositionViewPosition_EnsureInitialized(); return &StaticTileLayerIntoPositionViewPosition_Layer }
