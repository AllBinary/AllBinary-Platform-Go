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

type BuildingRTSFormInput struct {
    RTSFormInput
    IsUnitProducer bool
    BuildOnPathGameNotificationEvent *GameNotificationEvent
    SpotTakenGameNotificationEvent *GameNotificationEvent
    SelectBuildSpotGameNotificationEvent *GameNotificationEvent
    RoadCollisionGameNotificationEvent *GameNotificationEvent
    NoMoneyGameNotificationEvent *GameNotificationEvent
    BuildingCollisionGameNotificationEvent *GameNotificationEvent
    StructureToCloseCollisionGameNotificationEvent *GameNotificationEvent
    BuildingGameNotificationEvent *GameNotificationEvent
    MapEdgeGameNotificationEvent *GameNotificationEvent
    DropCellPositionHistory *DropCellPositionHistory
}

// The Java class BuildingRTSFormInput has subclasses so its variables are this interface
type IBuildingRTSFormInput interface {
    IRTSFormInput
    BuildingRTSFormInput_() *BuildingRTSFormInput
    SetAllBinaryGameLayerManager(allBinaryGameLayerManager IAllBinaryGameLayerManager)
    ProcessGameSpecific(associatedRtsLayer ICollidableDestroyableDamageableLayer, rtsPlayerLayerInterface RTSPlayerLayerInterface, layerManager IAllBinaryLayerManager, item IABCustomItem, itemIndex int)
    IsPositionBlocked() bool
    IsDemoLocked(item IABCustomItem) bool
    BuildFromMotionInput(rtsPlayerLayerInterface RTSPlayerLayerInterface, layerManager IAllBinaryLayerManager, item IABCustomItem, itemIndex int)
    AttemptBuild(rtsPlayerLayerInterface RTSPlayerLayerInterface, layerManager IAllBinaryLayerManager, layerInterface IRTSLayer, itemIndex int) bool
    IsBuildAttemptValid(rtsPlayerLayerInterface RTSPlayerLayerInterface, layerInterface IRTSLayer) bool
    Add(rtsPlayerLayerInterface RTSPlayerLayerInterface, layerManager IAllBinaryLayerManager, layerInterface IRTSLayer)
    IsSurroundingCellsOffMap(layerInterface IRTSLayer) bool
}

func (this *BuildingRTSFormInput) BuildingRTSFormInput_() *BuildingRTSFormInput {
    return this
}


func (this *BuildingRTSFormInput) initFields() {
    
    
    
    
    
    
    
    
    
    
    this.DropCellPositionHistory = DropCellPositionHistory_GetInstance()
}


func NewBuildingRTSFormInput(groupInterface []*Group, isUnitProducer bool) *BuildingRTSFormInput {
javaObject := new(BuildingRTSFormInput)
 return JavaInit_NewBuildingRTSFormInput(javaObject, javaObject, groupInterface, isUnitProducer) }
func JavaInit_NewBuildingRTSFormInput(this *BuildingRTSFormInput, javaSelf any, groupInterface []*Group, isUnitProducer bool) *BuildingRTSFormInput {
    
        JavaInit_NewRTSFormInput(&this.RTSFormInput, javaSelf, groupInterface)
        this.initFields()
        this.IsUnitProducer = isUnitProducer
        var smallIntegerSingletonFactory *SmallIntegerSingletonFactory = SmallIntegerSingletonFactory_GetInstance(); _ = smallIntegerSingletonFactory
        var basicColorFactory *BasicColorFactory = BasicColorFactory_GetInstance(); _ = basicColorFactory
        this.BuildOnPathGameNotificationEvent = NewGameNotificationEvent(this, RTSGameStrings_GetInstance().BUILD_ON_PATH, smallIntegerSingletonFactory.GetAt(2), basicColorFactory.PINK, BooleanFactory_GetInstance().FALSE)
        this.SpotTakenGameNotificationEvent = NewGameNotificationEvent(this, RTSGameStrings_GetInstance().SPOT_TAKEN, smallIntegerSingletonFactory.GetAt(2), basicColorFactory.PINK, BooleanFactory_GetInstance().FALSE)
        this.SelectBuildSpotGameNotificationEvent = NewGameNotificationEvent(this, RTSGameStrings_GetInstance().SELECT_BUILD_SPOT, smallIntegerSingletonFactory.GetAt(2), basicColorFactory.PINK, BooleanFactory_GetInstance().FALSE)
        this.RoadCollisionGameNotificationEvent = NewGameNotificationEvent(this, RTSGameStrings_GetInstance().ROAD_COLLISION, smallIntegerSingletonFactory.GetAt(2), basicColorFactory.PINK, BooleanFactory_GetInstance().FALSE)
        this.NoMoneyGameNotificationEvent = NewGameNotificationEvent(this, RTSGameStrings_GetInstance().NO_MONEY, smallIntegerSingletonFactory.GetAt(2), basicColorFactory.PINK, BooleanFactory_GetInstance().FALSE)
        this.BuildingCollisionGameNotificationEvent = NewGameNotificationEvent(this, RTSGameStrings_GetInstance().BUILDING_COLLISION, smallIntegerSingletonFactory.GetAt(2), basicColorFactory.PINK, BooleanFactory_GetInstance().FALSE)
        this.StructureToCloseCollisionGameNotificationEvent = NewGameNotificationEvent(this, RTSGameStrings_GetInstance().STRUCTURE_TO_CLOSE, smallIntegerSingletonFactory.GetAt(2), basicColorFactory.PINK, BooleanFactory_GetInstance().FALSE)
        this.BuildingGameNotificationEvent = NewGameNotificationEvent(this, RTSGameStrings_GetInstance().BUILDING, smallIntegerSingletonFactory.GetAt(2), basicColorFactory.PINK, BooleanFactory_GetInstance().FALSE)
        this.MapEdgeGameNotificationEvent = NewGameNotificationEvent(this, RTSGameStrings_GetInstance().MAP_EDGE, smallIntegerSingletonFactory.GetAt(2), basicColorFactory.PINK, BooleanFactory_GetInstance().FALSE)
    return this
}


// throws Exception
func (this *BuildingRTSFormInput) SetAllBinaryGameLayerManager(allBinaryGameLayerManager IAllBinaryGameLayerManager) {
allBinaryGameLayerManager = JavaDesktopDynamic(allBinaryGameLayerManager)

        this.RTSFormInput.SetAllBinaryGameLayerManager(allBinaryGameLayerManager)
        var geographicMapCompositeInterface GeographicMapCompositeInterface = func() GeographicMapCompositeInterface { value := any(allBinaryGameLayerManager); if value == nil { var zero GeographicMapCompositeInterface; return zero }; return value.(GeographicMapCompositeInterface) }(); _ = geographicMapCompositeInterface
        var geographicMapInterface IBasicGeographicMap = geographicMapCompositeInterface.GetGeographicMapInterface()[0]; _ = geographicMapInterface
        this.BuildOnPathGameNotificationEvent.SetBasicColorP(geographicMapInterface.GetForegroundBasicColor())
        this.SpotTakenGameNotificationEvent.SetBasicColorP(geographicMapInterface.GetForegroundBasicColor())
        this.SelectBuildSpotGameNotificationEvent.SetBasicColorP(geographicMapInterface.GetForegroundBasicColor())
        this.RoadCollisionGameNotificationEvent.SetBasicColorP(geographicMapInterface.GetForegroundBasicColor())
        this.NoMoneyGameNotificationEvent.SetBasicColorP(geographicMapInterface.GetForegroundBasicColor())
        this.BuildingCollisionGameNotificationEvent.SetBasicColorP(geographicMapInterface.GetForegroundBasicColor())
        this.StructureToCloseCollisionGameNotificationEvent.SetBasicColorP(geographicMapInterface.GetForegroundBasicColor())
        this.BuildingGameNotificationEvent.SetBasicColorP(geographicMapInterface.GetForegroundBasicColor())
        this.MapEdgeGameNotificationEvent.SetBasicColorP(geographicMapInterface.GetForegroundBasicColor())
}


// throws Exception
func (this *BuildingRTSFormInput) ProcessGameSpecific(associatedRtsLayer ICollidableDestroyableDamageableLayer, rtsPlayerLayerInterface RTSPlayerLayerInterface, layerManager IAllBinaryLayerManager, item IABCustomItem, itemIndex int) {
rtsPlayerLayerInterface = JavaDesktopDynamic(rtsPlayerLayerInterface)

associatedRtsLayer = JavaDesktopDynamic(associatedRtsLayer)

layerManager = JavaDesktopDynamic(layerManager)

item = JavaDesktopDynamic(item)

        this.RTSFormInput.Process(layerManager)
        this.BuildFromMotionInput(rtsPlayerLayerInterface, layerManager, item, itemIndex)
}


func (this *BuildingRTSFormInput) IsPositionBlocked() bool {
        return this.DropCellPositionHistory.IsCellPositionWithDrop(this.GetSelectedGeographicCellPosition())
}


func (this *BuildingRTSFormInput) IsDemoLocked(item IABCustomItem) bool {
item = JavaDesktopDynamic(item)

        var factoryItem *LayerInterfaceFactoryImageItem = func() *LayerInterfaceFactoryImageItem { value := any(item); if value == nil { var zero *LayerInterfaceFactoryImageItem; return zero }; return value.(*LayerInterfaceFactoryImageItem) }(); _ = factoryItem
        var layerInterfaceFactoryInterface DemoLockedWithCostLayerInterfaceFactoryInterface = func() DemoLockedWithCostLayerInterfaceFactoryInterface { value := any(factoryItem.GetLayerInterfaceFactoryInterface()); if value == nil { var zero DemoLockedWithCostLayerInterfaceFactoryInterface; return zero }; return value.(DemoLockedWithCostLayerInterfaceFactoryInterface) }(); _ = layerInterfaceFactoryInterface
        if LockedUtil_GetInstance().IsLocked() && layerInterfaceFactoryInterface.IsDemoLocked() {
            return true
        } else {
            return false
        }
    panic("unreachable")
}


// throws Exception
func (this *BuildingRTSFormInput) BuildFromMotionInput(rtsPlayerLayerInterface RTSPlayerLayerInterface, layerManager IAllBinaryLayerManager, item IABCustomItem, itemIndex int) {
rtsPlayerLayerInterface = JavaDesktopDynamic(rtsPlayerLayerInterface)

layerManager = JavaDesktopDynamic(layerManager)

item = JavaDesktopDynamic(item)

        var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
        this.LogUtil.PutF(commonStrings.START, this, "buildFromMotionInput")
        if layerManager == nil {
            panic(errors.New(fmt.Sprint()))
        }
        var geographicMapCompositeInterface GeographicMapCompositeInterface = func() GeographicMapCompositeInterface { value := any(layerManager); if value == nil { var zero GeographicMapCompositeInterface; return zero }; return value.(GeographicMapCompositeInterface) }(); _ = geographicMapCompositeInterface
        var geographicMapInterface IBasicGeographicMap = geographicMapCompositeInterface.GetGeographicMapInterface()[0]; _ = geographicMapInterface
        if this.IsDemoLocked(item) {
            rtsPlayerLayerInterface.Add(ErrorSound_GetInstance())
            LockedFeatureNotificationUtil_GetInstance().FireWithColor(geographicMapInterface.GetForegroundBasicColor())
            return
        }
        var geographicMapCellPosition IGeographicMapCellPosition = this.GetSelectedGeographicCellPosition(); _ = geographicMapCellPosition
        if geographicMapCellPosition != (*SimpleGeographicMapCellPositionFactory_NULL_GEOGRAPHIC_MAP_CELL_POSITION_Access()) {
            if !this.IsPositionBlocked() {
                var geographicMapCellType IGeographicMapCellType = geographicMapInterface.GetCellTypeAt(geographicMapCellPosition); _ = geographicMapCellType
                var raceTrackGeographicMapCellTypeFactory IRaceTrackGeographicMapCellTypeFactory = func() IRaceTrackGeographicMapCellTypeFactory { value := any(geographicMapInterface.GetGeographicMapCellTypeFactory()); if value == nil { var zero IRaceTrackGeographicMapCellTypeFactory; return zero }; return value.(IRaceTrackGeographicMapCellTypeFactory) }(); _ = raceTrackGeographicMapCellTypeFactory
                if !raceTrackGeographicMapCellTypeFactory.IsPath(geographicMapCellType) {
                    if this.NewUnconstructedRTSLayerInterfaceArray[itemIndex] == CollidableDestroyableDamageableLayer_GetNullInstance() {
                        this.NewUnconstructedRTSLayerInterfaceArray[itemIndex] = this.GetInstance(layerManager, item, geographicMapCellPosition)
                    } else {
                        var positionedLayer IRTSLayer = func() IRTSLayer { value := any(this.NewUnconstructedRTSLayerInterfaceArray[itemIndex]); if value == nil { var zero IRTSLayer; return zero }; return value.(IRTSLayer) }(); _ = positionedLayer
                        var cellPoint IGPoint = geographicMapCellPosition.GetPoint(); _ = cellPoint
                        positionedLayer.SetPosition(cellPoint.GetX(), cellPoint.GetY(), cellPoint.GetZ())
                        positionedLayer.RTSLayer_().GeographicMapCellPositionAreaBase.Update(geographicMapInterface)
                    }
                    var rtsLayer IRTSLayer = func() IRTSLayer { value := any(this.NewUnconstructedRTSLayerInterfaceArray[itemIndex]); if value == nil { var zero IRTSLayer; return zero }; return value.(IRTSLayer) }(); _ = rtsLayer
                    this.AttemptBuild(rtsPlayerLayerInterface, layerManager, rtsLayer, itemIndex)
                } else {
                    rtsPlayerLayerInterface.Add(ErrorSound_GetInstance())
                    if !rtsPlayerLayerInterface.ImplmentsArtificialIntelligenceCompositeInterface() {
                        GameNotificationEventHandler_GetInstance().FireEvent(this.BuildOnPathGameNotificationEvent)
                    }
                }
            } else {
                rtsPlayerLayerInterface.Add(ErrorSound_GetInstance())
                if !rtsPlayerLayerInterface.ImplmentsArtificialIntelligenceCompositeInterface() {
                    GameNotificationEventHandler_GetInstance().FireEvent(this.SpotTakenGameNotificationEvent)
                }
            }
        } else {
            rtsPlayerLayerInterface.Add(ErrorSound_GetInstance())
            if !rtsPlayerLayerInterface.ImplmentsArtificialIntelligenceCompositeInterface() {
                GameNotificationEventHandler_GetInstance().FireEvent(this.SelectBuildSpotGameNotificationEvent)
            }
        }
}


// throws Exception
func (this *BuildingRTSFormInput) AttemptBuild(rtsPlayerLayerInterface RTSPlayerLayerInterface, layerManager IAllBinaryLayerManager, layerInterface IRTSLayer, itemIndex int) bool {
rtsPlayerLayerInterface = JavaDesktopDynamic(rtsPlayerLayerInterface)

layerManager = JavaDesktopDynamic(layerManager)

layerInterface = JavaDesktopDynamic(layerInterface)

        this.LogUtil.PutF(JavaDesktopString(NewStringMaker().Append("Layer: ").Append(StringUtil_GetInstance().ToString(layerInterface))), this, "attemptBuild")
        var geographicMapCellPositionArea IGeographicMapCellPositionAreaBase = layerInterface.RTSLayer_().GeographicMapCellPositionAreaBase; _ = geographicMapCellPositionArea
        var occupyList IBasicArrayList = geographicMapCellPositionArea.GetOccupyingGeographicMapCellPositionList(); _ = occupyList
        if !this.IsBuildAttemptValid(rtsPlayerLayerInterface, layerInterface) {
            return false
        }
        var geographicMapCellType IGeographicMapCellType; _ = geographicMapCellType
        for index := int(occupyList.Size() - 1); index >= 0; index-- {
            var geographicMapCompositeInterface GeographicMapCompositeInterface = func() GeographicMapCompositeInterface { value := any(layerManager); if value == nil { var zero GeographicMapCompositeInterface; return zero }; return value.(GeographicMapCompositeInterface) }(); _ = geographicMapCompositeInterface
            var geographicMapInterface IBasicGeographicMap = geographicMapCompositeInterface.GetGeographicMapInterface()[0]; _ = geographicMapInterface
            geographicMapCellType = geographicMapInterface.GetCellTypeAt(func() IGeographicMapCellPosition { value := any(occupyList.Get(index)); if value == nil { var zero IGeographicMapCellPosition; return zero }; return value.(IGeographicMapCellPosition) }())
            var raceTrackGeographicMapCellTypeFactory IRaceTrackGeographicMapCellTypeFactory = func() IRaceTrackGeographicMapCellTypeFactory { value := any(geographicMapInterface.GetGeographicMapCellTypeFactory()); if value == nil { var zero IRaceTrackGeographicMapCellTypeFactory; return zero }; return value.(IRaceTrackGeographicMapCellTypeFactory) }(); _ = raceTrackGeographicMapCellTypeFactory
            if raceTrackGeographicMapCellTypeFactory.IsPath(geographicMapCellType) {
                rtsPlayerLayerInterface.Add(ErrorSound_GetInstance())
                if !rtsPlayerLayerInterface.ImplmentsArtificialIntelligenceCompositeInterface() {
                    GameNotificationEventHandler_GetInstance().FireEvent(this.RoadCollisionGameNotificationEvent)
                }
                return false
            }
        }
        var cost int = layerInterface.GetCost(); _ = cost
        var capital ICapital = rtsPlayerLayerInterface.GetCapital(); _ = capital
        var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
        stringBuffer.Append("Trying to Build: ")
        stringBuffer.Append(layerInterface.GetName())
        stringBuffer.Append(" for: $")
        stringBuffer.Appendint(cost)
        stringBuffer.Append(" with ")
        stringBuffer.Appendint(capital.GetTotalMoney())
        this.LogUtil.PutF(JavaDesktopString(stringBuffer), this, "attemptBuild")
        if cost <= capital.GetTotalMoney() {
            layerInterface.Construct(rtsPlayerLayerInterface)
            this.NewUnconstructedRTSLayerInterfaceArray[itemIndex] = CollidableDestroyableDamageableLayer_GetNullInstance()
            capital.RemoveMoney(cost)
            this.Add(rtsPlayerLayerInterface, layerManager, layerInterface)
            return true
        } else {
            rtsPlayerLayerInterface.Add(ErrorSound_GetInstance())
            if !rtsPlayerLayerInterface.ImplmentsArtificialIntelligenceCompositeInterface() {
                GameNotificationEventHandler_GetInstance().FireEvent(this.NoMoneyGameNotificationEvent)
            }
            return false
        }
    panic("unreachable")
}


// throws Exception
func (this *BuildingRTSFormInput) IsBuildAttemptValid(rtsPlayerLayerInterface RTSPlayerLayerInterface, layerInterface IRTSLayer) bool {
rtsPlayerLayerInterface = JavaDesktopDynamic(rtsPlayerLayerInterface)

layerInterface = JavaDesktopDynamic(layerInterface)

        var geographicMapCellPositionArea IGeographicMapCellPositionAreaBase = layerInterface.RTSLayer_().GeographicMapCellPositionAreaBase; _ = geographicMapCellPositionArea
        var occupyList IBasicArrayList = geographicMapCellPositionArea.GetOccupyingGeographicMapCellPositionList(); _ = occupyList
        if this.DropCellPositionHistory.AnyCellPositionWithDrop(occupyList) {
            rtsPlayerLayerInterface.Add(ErrorSound_GetInstance())
            if !rtsPlayerLayerInterface.ImplmentsArtificialIntelligenceCompositeInterface() {
                GameNotificationEventHandler_GetInstance().FireEvent(this.BuildingCollisionGameNotificationEvent)
            }
            return false
        }
        if this.IsUnitProducer && this.DropCellPositionHistory.AnyCellPositionWithDrop(geographicMapCellPositionArea.GetSurroundingGeographicMapCellPositionList()) {
            rtsPlayerLayerInterface.Add(ErrorSound_GetInstance())
            if !rtsPlayerLayerInterface.ImplmentsArtificialIntelligenceCompositeInterface() {
                GameNotificationEventHandler_GetInstance().FireEvent(this.StructureToCloseCollisionGameNotificationEvent)
            }
            return false
        } else {
            if this.IsSurroundingCellsOffMap(layerInterface) {
                rtsPlayerLayerInterface.Add(ErrorSound_GetInstance())
                if !rtsPlayerLayerInterface.ImplmentsArtificialIntelligenceCompositeInterface() {
                    GameNotificationEventHandler_GetInstance().FireEvent(this.MapEdgeGameNotificationEvent)
                }
                return false
            }
        }
        return true
}


// throws Exception
func (this *BuildingRTSFormInput) Add(rtsPlayerLayerInterface RTSPlayerLayerInterface, layerManager IAllBinaryLayerManager, layerInterface IRTSLayer) {
rtsPlayerLayerInterface = JavaDesktopDynamic(rtsPlayerLayerInterface)

layerManager = JavaDesktopDynamic(layerManager)

layerInterface = JavaDesktopDynamic(layerInterface)

        var geographicMapCellPositionArea IGeographicMapCellPositionAreaBase = layerInterface.RTSLayer_().GeographicMapCellPositionAreaBase; _ = geographicMapCellPositionArea
        var occupyList IBasicArrayList = geographicMapCellPositionArea.GetOccupyingGeographicMapCellPositionList(); _ = occupyList
        this.DropCellPositionHistory.AddAll(occupyList, layerInterface)
        var rtsPlayerGameInput IRTSPlayerGameInput = func() IRTSPlayerGameInput { value := any(rtsPlayerLayerInterface.GetPlayerGameInput()); if value == nil { var zero IRTSPlayerGameInput; return zero }; return value.(IRTSPlayerGameInput) }(); _ = rtsPlayerGameInput
        rtsPlayerGameInput.SetSelectedRTSLayer(layerInterface, this.GetSelectedGeographicCellPosition())
        layerManager.Append(layerInterface)
        rtsPlayerLayerInterface.Add(BuildingSound_GetInstance())
        if !rtsPlayerLayerInterface.ImplmentsArtificialIntelligenceCompositeInterface() {
            GameNotificationEventHandler_GetInstance().FireEvent(this.BuildingGameNotificationEvent)
        }
}


func (this *BuildingRTSFormInput) IsSurroundingCellsOffMap(layerInterface IRTSLayer) bool {
layerInterface = JavaDesktopDynamic(layerInterface)

        var geographicMapCellPositionArea IGeographicMapCellPositionAreaBase = layerInterface.RTSLayer_().GeographicMapCellPositionAreaBase; _ = geographicMapCellPositionArea
        var occupyList IBasicArrayList = geographicMapCellPositionArea.GetOccupyingGeographicMapCellPositionList(); _ = occupyList
        var surroundList IBasicArrayList = geographicMapCellPositionArea.GetSurroundingGeographicMapCellPositionList(); _ = surroundList
        var occupySize int = occupyList.Size(); _ = occupySize
        var surroundSize int = surroundList.Size(); _ = surroundSize
        var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
        stringBuffer.Append("occupySize: ")
        stringBuffer.Appendint(occupySize)
        stringBuffer.Append(" surroundSize: ")
        stringBuffer.Appendint(surroundSize)
        stringBuffer.Append(" surroundList: ")
        stringBuffer.Append(StringUtil_GetInstance().ToString(surroundList))
        this.LogUtil.PutF(JavaDesktopString(stringBuffer), this, "isSurroundingCellsOffMap")
        var isSurroundOffMap bool = false; _ = isSurroundOffMap
        if occupySize == 1 && surroundSize != 8 {
            isSurroundOffMap = true
        } else if occupySize == 4 && surroundSize != 12 {
            isSurroundOffMap = true
        }
        if occupySize == 0 || isSurroundOffMap {
            return true
        } else {
            return false
        }
    panic("unreachable")
}
