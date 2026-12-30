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

type TiledLayerFactory struct {
}


func NewTiledLayerFactory() *TiledLayerFactory {
javaObject := new(TiledLayerFactory)
 return JavaInit_NewTiledLayerFactory(javaObject, javaObject) }
func JavaInit_NewTiledLayerFactory(this *TiledLayerFactory, javaSelf any) *TiledLayerFactory {
    
    return this
}


func (this *TiledLayerFactory) GetInstance(raceTrackData IRaceTrackData) *TiledLayer {
raceTrackData = JavaDesktopDynamic(raceTrackData)

        var mapArray [][]int = raceTrackData.GetMapArray(); _ = mapArray
        return NewTiledLayer(len(mapArray[0]), len(mapArray), raceTrackData.GetTileSetImage(), raceTrackData.GetCellWidth(), raceTrackData.GetCellHeight())
}


func (this *TiledLayerFactory) GetMiniInstance(raceTrackData IRaceTrackData) *TiledLayer {
raceTrackData = JavaDesktopDynamic(raceTrackData)

        var mapArray [][]int = raceTrackData.GetMapArray(); _ = mapArray
        return NewTiledLayer(len(mapArray[0]), len(mapArray), raceTrackData.GetMiniTileSetImage(), raceTrackData.GetMiniCellWidth(), raceTrackData.GetMiniCellHeight())
}
