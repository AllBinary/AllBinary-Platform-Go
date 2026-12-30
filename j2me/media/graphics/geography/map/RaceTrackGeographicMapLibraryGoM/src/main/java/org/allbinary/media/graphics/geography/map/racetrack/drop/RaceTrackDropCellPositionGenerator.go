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

type RaceTrackDropCellPositionGenerator struct {
javaDesktopSelf any

    BaseDropCellPositionGenerator
    List IBasicArrayList
    TimeDelayHelper ITimeDelayHelper
    STRAIGHTAWAY int
    RaceTrackGeographicMap RaceTrackGeographicMapInterface
    RaceTrackGeographicMapCellTypeFactory IGeographicMapCellTypeFactory
    BasicArrayListUtil *BasicArrayListUtil
}

// The Java class RaceTrackDropCellPositionGenerator has subclasses so its variables are this interface
type IRaceTrackDropCellPositionGenerator interface {
    IBaseDropCellPositionGenerator
    RaceTrackDropCellPositionGenerator_() *RaceTrackDropCellPositionGenerator
    Init()
    IsDropAllowedAt(geographicMapCellPosition IGeographicMapCellPosition) bool
    Update(allBinaryGameLayerManager IAllBinaryGameLayerManager, geographicMapInterface IBasicGeographicMap)
    ProcessTick(allBinaryLayerManager IAllBinaryLayerManager)
    Drop(allBinaryLayerManager IAllBinaryLayerManager, index int)
}

func (this *RaceTrackDropCellPositionGenerator) RaceTrackDropCellPositionGenerator_() *RaceTrackDropCellPositionGenerator {
    return this
}


func (this *RaceTrackDropCellPositionGenerator) initFields() {
    this.List = NewBasicArrayListD()
    
    this.STRAIGHTAWAY = 4
    this.RaceTrackGeographicMap = (*NullRaceTrackGeographicMap_NULL_RACE_TRACK_GEOGRAPHIC_MAP_Access())
    this.RaceTrackGeographicMapCellTypeFactory = GeographicMapCellTypeFactory_GetInstance()
    this.BasicArrayListUtil = BasicArrayListUtil_GetInstance()
}


func NewRaceTrackDropCellPositionGenerator() *RaceTrackDropCellPositionGenerator {
javaObject := new(RaceTrackDropCellPositionGenerator)
 return JavaInit_NewRaceTrackDropCellPositionGenerator(javaObject, javaObject) }
func JavaInit_NewRaceTrackDropCellPositionGenerator(this *RaceTrackDropCellPositionGenerator, javaSelf any) *RaceTrackDropCellPositionGenerator {
this.javaDesktopSelf = javaSelf

    
    JavaInit_NewBaseDropCellPositionGenerator(&this.BaseDropCellPositionGenerator, javaSelf)
    this.initFields()
        this.TimeDelayHelper = NewTimeDelayHelper(10000)
    return this
}


func (this *RaceTrackDropCellPositionGenerator) Init() {
        this.List.Clear()
}


// throws Exception
func (this *RaceTrackDropCellPositionGenerator) IsDropAllowedAt(geographicMapCellPosition IGeographicMapCellPosition) bool {
geographicMapCellPosition = JavaDesktopDynamic(geographicMapCellPosition)

        var raceTrackGeographicMapCellType *RaceTrackGeographicMapCellType = func() *RaceTrackGeographicMapCellType { value := any(this.RaceTrackGeographicMap.GetCellTypeAt(geographicMapCellPosition)); if value == nil { var zero *RaceTrackGeographicMapCellType; return zero }; return value.(*RaceTrackGeographicMapCellType) }(); _ = raceTrackGeographicMapCellType
        var raceTrackGeographicMapCellTypeFactory IRaceTrackGeographicMapCellTypeFactory = func() IRaceTrackGeographicMapCellTypeFactory { value := any(this.RaceTrackGeographicMapCellTypeFactory); if value == nil { var zero IRaceTrackGeographicMapCellTypeFactory; return zero }; return value.(IRaceTrackGeographicMapCellTypeFactory) }(); _ = raceTrackGeographicMapCellTypeFactory
        if raceTrackGeographicMapCellType == raceTrackGeographicMapCellTypeFactory.RaceTrackGeographicMapCellTypeFactory_().HORIZONTAL_STRAIGHT_ROAD_CELL_TYPE || raceTrackGeographicMapCellType == raceTrackGeographicMapCellTypeFactory.RaceTrackGeographicMapCellTypeFactory_().VERTICAL_STRAIGHT_ROAD_CELL_TYPE {
            return true
        }
        return false
}


// throws Exception
func (this *RaceTrackDropCellPositionGenerator) Update(allBinaryGameLayerManager IAllBinaryGameLayerManager, geographicMapInterface IBasicGeographicMap) {
allBinaryGameLayerManager = JavaDesktopDynamic(allBinaryGameLayerManager)

geographicMapInterface = JavaDesktopDynamic(geographicMapInterface)

        this.Init()
        var baseRaceTrackGeographicMap IBaseRaceTrackGeographicMap = func() IBaseRaceTrackGeographicMap { value := any(geographicMapInterface); if value == nil { var zero IBaseRaceTrackGeographicMap; return zero }; return value.(IBaseRaceTrackGeographicMap) }(); _ = baseRaceTrackGeographicMap
        this.RaceTrackGeographicMap = baseRaceTrackGeographicMap
        this.RaceTrackGeographicMapCellTypeFactory = func() IRaceTrackGeographicMapCellTypeFactory { value := any(baseRaceTrackGeographicMap.GetGeographicMapCellTypeFactory()); if value == nil { var zero IRaceTrackGeographicMapCellTypeFactory; return zero }; return value.(IRaceTrackGeographicMapCellTypeFactory) }()
        var roadGeographicMapCellHistory *GeographicMapCellHistory = RaceTrackRoadsGeographicMapCellHistoryFactory_GetInstance(); _ = roadGeographicMapCellHistory
        var trackedList IBasicArrayList = roadGeographicMapCellHistory.GetTracked(); _ = trackedList
        var geographicMapCellPosition IGeographicMapCellPosition; _ = geographicMapCellPosition
        var lastIndex int = trackedList.Size() - 1; _ = lastIndex
        var total int; _ = total
        var ahead int; _ = ahead
        for index := int(lastIndex); index > 0; index-- {
            geographicMapCellPosition = func() IGeographicMapCellPosition { value := any(trackedList.Get(index)); if value == nil { var zero IGeographicMapCellPosition; return zero }; return value.(IGeographicMapCellPosition) }()
            total = 0
            ahead = index
            for this.IsDropAllowedAt(func() IGeographicMapCellPosition { value := any(trackedList.Get(ahead)); if value == nil { var zero IGeographicMapCellPosition; return zero }; return value.(IGeographicMapCellPosition) }()) {
                total++
                if total > this.STRAIGHTAWAY {
                    this.List.Add(geographicMapCellPosition)
                    break
                }
                ahead++
                if ahead > lastIndex {
                    break
                }
            }
        }
        var size int = this.List.Size(); _ = size
        for index := int(size - 1); index >= 0; index-- {
            JavaDesktopDynamic[IRaceTrackDropCellPositionGenerator](this).Drop(allBinaryGameLayerManager, index)
        }
}


// throws Exception
func (this *RaceTrackDropCellPositionGenerator) ProcessTick(allBinaryLayerManager IAllBinaryLayerManager) {
allBinaryLayerManager = JavaDesktopDynamic(allBinaryLayerManager)

        if this.TimeDelayHelper.IsTime(GameTickTimeDelayHelperFactory_GetInstance().StartTime) {
            var index int = this.BasicArrayListUtil.GetRandomIndex(this.List); _ = index
            JavaDesktopDynamic[IRaceTrackDropCellPositionGenerator](this).Drop(allBinaryLayerManager, index)
        }
}


// throws Exception
func (this *RaceTrackDropCellPositionGenerator) Drop(allBinaryLayerManager IAllBinaryLayerManager, index int) {
allBinaryLayerManager = JavaDesktopDynamic(allBinaryLayerManager)

        panic(errors.New(JavaDesktopString(CommonStrings_GetInstance().NOT_IMPLEMENTED)))
}

func (this *RaceTrackDropCellPositionGenerator) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *RaceTrackDropCellPositionGenerator) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
