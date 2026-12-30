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

type BaseRaceTrackGeographicMap struct {
javaDesktopSelf any

    BasicGeographicMap
    LogUtil *LogUtil
    RaceTrackInfo *RaceTrackInfo
    RaceTrackData IRaceTrackData
    MiniGeographicMap IBasicGeographicMap
}

// Implements RaceTrackGeographicMapInterface

// The Java class BaseRaceTrackGeographicMap has subclasses so its variables are this interface
type IBaseRaceTrackGeographicMap interface {
    IBasicGeographicMap
    BaseRaceTrackGeographicMap_() *BaseRaceTrackGeographicMap
    GetRaceTrackInfo() *RaceTrackInfo
    SetRaceTrackInfo(aRaceTrackInfo *RaceTrackInfo)
    SetMiniBasicGeographicMap(miniBasicGeographicMap IBasicGeographicMap)
    GetMiniBasicGeographicMap() IBasicGeographicMap
    GetRaceTrackData() IRaceTrackData
    SetRaceTrackData(raceTrackData IRaceTrackData)
    GetId() int
    GetName() string
    Reset()
    GetAllBinaryTiledLayer() IAllBinaryTiledLayer
    GetCellTypeFromMapCellTypeInt(cellTypeId int) int
    GetCellTypeAt(cellPosition IGeographicMapCellPosition) IGeographicMapCellType
    GetForegroundBasicColor() *BasicColor
    GetBackgroundBasicColor() *BasicColor
}

func (this *BaseRaceTrackGeographicMap) BaseRaceTrackGeographicMap_() *BaseRaceTrackGeographicMap {
    return this
}


func (this *BaseRaceTrackGeographicMap) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    
    
    
}


func NewBaseRaceTrackGeographicMap(raceTrackInfo *RaceTrackInfo, raceTrackData IRaceTrackData, tiledLayer IAllBinaryTiledLayer, miniGeographicMap IBasicGeographicMap, geographicMapCellPositionFactoryInterface GeographicMapCellPositionFactoryInterface, geographicMapCellPositionBaseFactory IGeographicMapCellPositionBaseFactory, geographicMapCellTypeFactory IGeographicMapCellTypeFactory) *BaseRaceTrackGeographicMap {
geographicMapCellPositionFactoryInterface = JavaDesktopDynamic(geographicMapCellPositionFactoryInterface)

raceTrackData = JavaDesktopDynamic(raceTrackData)

tiledLayer = JavaDesktopDynamic(tiledLayer)

miniGeographicMap = JavaDesktopDynamic(miniGeographicMap)

geographicMapCellPositionBaseFactory = JavaDesktopDynamic(geographicMapCellPositionBaseFactory)

geographicMapCellTypeFactory = JavaDesktopDynamic(geographicMapCellTypeFactory)

javaObject := new(BaseRaceTrackGeographicMap)
 return JavaInit_NewBaseRaceTrackGeographicMap(javaObject, javaObject, raceTrackInfo, raceTrackData, tiledLayer, miniGeographicMap, geographicMapCellPositionFactoryInterface, geographicMapCellPositionBaseFactory, geographicMapCellTypeFactory) }
func JavaInit_NewBaseRaceTrackGeographicMap(this *BaseRaceTrackGeographicMap, javaSelf any, raceTrackInfo *RaceTrackInfo, raceTrackData IRaceTrackData, tiledLayer IAllBinaryTiledLayer, miniGeographicMap IBasicGeographicMap, geographicMapCellPositionFactoryInterface GeographicMapCellPositionFactoryInterface, geographicMapCellPositionBaseFactory IGeographicMapCellPositionBaseFactory, geographicMapCellTypeFactory IGeographicMapCellTypeFactory) *BaseRaceTrackGeographicMap {
geographicMapCellPositionFactoryInterface = JavaDesktopDynamic(geographicMapCellPositionFactoryInterface)

this.javaDesktopSelf = javaSelf

raceTrackData = JavaDesktopDynamic(raceTrackData)

tiledLayer = JavaDesktopDynamic(tiledLayer)

miniGeographicMap = JavaDesktopDynamic(miniGeographicMap)

geographicMapCellPositionBaseFactory = JavaDesktopDynamic(geographicMapCellPositionBaseFactory)

geographicMapCellTypeFactory = JavaDesktopDynamic(geographicMapCellTypeFactory)

    
        JavaInit_NewBasicGeographicMap(&this.BasicGeographicMap, javaSelf, raceTrackInfo.GetId(), raceTrackInfo.GetName(), raceTrackData.GetCellTypeIdToGeographicMapCellTypeArray(), tiledLayer, raceTrackInfo.GetForegroundBasicColor(), raceTrackInfo.GetBackgroundBasicColor(), geographicMapCellPositionFactoryInterface, geographicMapCellPositionBaseFactory, geographicMapCellTypeFactory)
        this.initFields()
        this.RaceTrackInfo = raceTrackInfo
        this.RaceTrackData = raceTrackData
        this.MiniGeographicMap = miniGeographicMap
        var miniTiledLayer IAllBinaryTiledLayer = this.MiniGeographicMap.GetAllBinaryTiledLayer(); _ = miniTiledLayer
        if miniTiledLayer.GetColumns() != this.GetGeographicMapCellPositionFactory().GetColumns() {
            var error_ string = JavaDesktopString(NewStringMaker().Append("RaceTrackMap has incorrect Mini Map columns: ").Appendint(miniTiledLayer.GetColumns()).Append(" != ").Appendint(this.GetGeographicMapCellPositionFactory().GetColumns())); _ = error_
            var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
            this.LogUtil.PutF(commonStrings.EXCEPTION, this, commonStrings.CONSTRUCTOR)
            panic(errors.New(JavaDesktopString(error_)))
        }
        if miniTiledLayer.GetRows() != this.GetGeographicMapCellPositionFactory().GetRows() {
            var error_ string = "RaceTrackMap has incorrect Mini Map rows"; _ = error_
            var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
            this.LogUtil.PutF(commonStrings.EXCEPTION, this, commonStrings.CONSTRUCTOR)
            panic(errors.New(JavaDesktopString(error_)))
        }
    return this
}


func (this *BaseRaceTrackGeographicMap) GetRaceTrackInfo() *RaceTrackInfo {
        return this.RaceTrackInfo
}


func (this *BaseRaceTrackGeographicMap) SetRaceTrackInfo(aRaceTrackInfo *RaceTrackInfo) {
        this.RaceTrackInfo = aRaceTrackInfo
}


func (this *BaseRaceTrackGeographicMap) SetMiniBasicGeographicMap(miniBasicGeographicMap IBasicGeographicMap) {
miniBasicGeographicMap = JavaDesktopDynamic(miniBasicGeographicMap)

        this.MiniGeographicMap = miniBasicGeographicMap
}


func (this *BaseRaceTrackGeographicMap) GetMiniBasicGeographicMap() IBasicGeographicMap {
        return this.MiniGeographicMap
}


func (this *BaseRaceTrackGeographicMap) GetRaceTrackData() IRaceTrackData {
        return this.RaceTrackData
}


func (this *BaseRaceTrackGeographicMap) SetRaceTrackData(raceTrackData IRaceTrackData) {
raceTrackData = JavaDesktopDynamic(raceTrackData)

        this.RaceTrackData = raceTrackData
}


func (this *BaseRaceTrackGeographicMap) GetId() int {
        return this.BasicGeographicMap.GetId()
}


func (this *BaseRaceTrackGeographicMap) GetName() string {
        return this.BasicGeographicMap.GetName()
}


func (this *BaseRaceTrackGeographicMap) Reset() {
        this.BasicGeographicMap.Reset()
}


func (this *BaseRaceTrackGeographicMap) GetAllBinaryTiledLayer() IAllBinaryTiledLayer {
        return this.BasicGeographicMap.GetAllBinaryTiledLayer()
}


func (this *BaseRaceTrackGeographicMap) GetCellTypeFromMapCellTypeInt(cellTypeId int) int {
        return this.BasicGeographicMap.GetCellTypeFromMapCellTypeInt(cellTypeId)
}


// throws Exception
func (this *BaseRaceTrackGeographicMap) GetCellTypeAt(cellPosition IGeographicMapCellPosition) IGeographicMapCellType {
cellPosition = JavaDesktopDynamic(cellPosition)

        return this.BasicGeographicMap.GetCellTypeAt(cellPosition)
}


func (this *BaseRaceTrackGeographicMap) GetForegroundBasicColor() *BasicColor {
        return this.BasicGeographicMap.GetForegroundBasicColor()
}


func (this *BaseRaceTrackGeographicMap) GetBackgroundBasicColor() *BasicColor {
        return this.BasicGeographicMap.GetBackgroundBasicColor()
}

func (this *BaseRaceTrackGeographicMap) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *BaseRaceTrackGeographicMap) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
