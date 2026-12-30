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

type BasicGeographicMapFactory struct {
}


func NewBasicGeographicMapFactory() *BasicGeographicMapFactory {
javaObject := new(BasicGeographicMapFactory)
 return JavaInit_NewBasicGeographicMapFactory(javaObject, javaObject) }
func JavaInit_NewBasicGeographicMapFactory(this *BasicGeographicMapFactory, javaSelf any) *BasicGeographicMapFactory {
    
    return this
}


// throws Exception
func (this *BasicGeographicMapFactory) GetInstance(raceTrackInfo *RaceTrackInfo, raceTrackData IRaceTrackData, tiledLayerFactoryInterface AllBinaryTiledLayerFactoryInterface, geographicMapCellPositionFactoryInterface GeographicMapCellPositionFactoryInterface, geographicMapCellTypeFactory IGeographicMapCellTypeFactory) IBasicGeographicMap {
tiledLayerFactoryInterface = JavaDesktopDynamic(tiledLayerFactoryInterface)

geographicMapCellPositionFactoryInterface = JavaDesktopDynamic(geographicMapCellPositionFactoryInterface)

raceTrackData = JavaDesktopDynamic(raceTrackData)

geographicMapCellTypeFactory = JavaDesktopDynamic(geographicMapCellTypeFactory)

        return NewBasicGeographicMap(SmallIntegerSingletonFactory_GetInstance().GetAt(int(raceTrackInfo.GetId()) + 100 + 1), raceTrackInfo.GetName(), raceTrackData.GetCellTypeIdToGeographicMapCellTypeArray(), tiledLayerFactoryInterface.GetMiniInstance(raceTrackData), BasicColorFactory_GetInstance().CLEAR_COLOR, BasicColorFactory_GetInstance().CLEAR_COLOR, geographicMapCellPositionFactoryInterface, NewGeographicMapCellPositionBaseFactory(), geographicMapCellTypeFactory)
}
