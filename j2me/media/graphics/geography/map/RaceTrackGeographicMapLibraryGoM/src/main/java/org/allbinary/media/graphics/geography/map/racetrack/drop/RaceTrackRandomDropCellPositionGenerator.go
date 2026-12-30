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

type RaceTrackRandomDropCellPositionGenerator struct {
    RaceTrackDropCellPositionGenerator
    MyRandomFactory *MyRandomFactory
    CellsPerRowOrColumn int
    TotalCells int
    RowArray []int
    ColumnArray []int
    CellWidth int
    CellHeight int
}

var RaceTrackRandomDropCellPositionGenerator_SINGLETON *RaceTrackRandomDropCellPositionGenerator 

func (this *RaceTrackRandomDropCellPositionGenerator) initFields() {
    this.MyRandomFactory = MyRandomFactory_GetInstance()
    this.CellsPerRowOrColumn = 3
    this.TotalCells = this.CellsPerRowOrColumn * this.CellsPerRowOrColumn
    this.RowArray = []int{0, 1, 2, 0, 1, 2, 0, 1, 2}
    this.ColumnArray = []int{0, 0, 0, 1, 1, 1, 2, 2, 2}
    
    
}


func RaceTrackRandomDropCellPositionGenerator_GetInstance() *RaceTrackRandomDropCellPositionGenerator {
RaceTrackRandomDropCellPositionGenerator_EnsureInitialized()

        return (*RaceTrackRandomDropCellPositionGenerator_SINGLETON_Access())
}


func NewRaceTrackRandomDropCellPositionGenerator() *RaceTrackRandomDropCellPositionGenerator {
javaObject := new(RaceTrackRandomDropCellPositionGenerator)
 return JavaInit_NewRaceTrackRandomDropCellPositionGenerator(javaObject, javaObject) }
func JavaInit_NewRaceTrackRandomDropCellPositionGenerator(this *RaceTrackRandomDropCellPositionGenerator, javaSelf any) *RaceTrackRandomDropCellPositionGenerator {
RaceTrackRandomDropCellPositionGenerator_EnsureInitialized()

    
    JavaInit_NewRaceTrackDropCellPositionGenerator(&this.RaceTrackDropCellPositionGenerator, javaSelf)
    this.initFields()
    return this
}


// throws Exception
func (this *RaceTrackRandomDropCellPositionGenerator) Update(allBinaryGameLayerManager IAllBinaryGameLayerManager, geographicMapInterface IBasicGeographicMap) {
allBinaryGameLayerManager = JavaDesktopDynamic(allBinaryGameLayerManager)

geographicMapInterface = JavaDesktopDynamic(geographicMapInterface)

        this.RaceTrackDropCellPositionGenerator.Update(allBinaryGameLayerManager, geographicMapInterface)
        var tiledLayer IAllBinaryTiledLayer = geographicMapInterface.GetAllBinaryTiledLayer(); _ = tiledLayer
        this.CellWidth = tiledLayer.GetCellWidth() / this.CellsPerRowOrColumn
        this.CellHeight = tiledLayer.GetCellHeight() / this.CellsPerRowOrColumn
}


// throws Exception
func (this *RaceTrackRandomDropCellPositionGenerator) Drop(allBinaryLayerManager IAllBinaryLayerManager, index int) {
allBinaryLayerManager = JavaDesktopDynamic(allBinaryLayerManager)

        var geographicMapCellPosition IGeographicMapCellPosition = func() IGeographicMapCellPosition { value := any(this.List.Get(index)); if value == nil { var zero IGeographicMapCellPosition; return zero }; return value.(IGeographicMapCellPosition) }(); _ = geographicMapCellPosition
        var point IGPoint = geographicMapCellPosition.GetPoint(); _ = point
        var randomCell int = this.MyRandomFactory.GetAbsoluteNextInt(this.TotalCells); _ = randomCell
        var row int = this.RowArray[randomCell]; _ = row
        var column int = this.ColumnArray[randomCell]; _ = column
        var x int = point.GetX() + (row * this.CellWidth); _ = x
        var y int = point.GetY() + (column * this.CellHeight); _ = y
        var pickedUpLayerInterfaceFactory PickedUpLayerInterfaceFactoryInterface = DropLayerFactory_GetInstance().GetRandomInstance(); _ = pickedUpLayerInterfaceFactory
        var tiledLayer IAllBinaryTiledLayer = this.RaceTrackGeographicMap.GetAllBinaryTiledLayer(); _ = tiledLayer
        var pickupLayer *RaceTrackPickupLayer = func() *RaceTrackPickupLayer { value := any(PickupLayerCircularStaticPool_GetInstance().GetInstanceXYZ(pickedUpLayerInterfaceFactory, x, y, tiledLayer.GetZP() + 3)); if value == nil { var zero *RaceTrackPickupLayer; return zero }; return value.(*RaceTrackPickupLayer) }(); _ = pickupLayer
        pickupLayer.SetTiledLayer(tiledLayer)
        allBinaryLayerManager.Append(pickupLayer)
}

var RaceTrackRandomDropCellPositionGenerator_classInit JavaClassInit
func RaceTrackRandomDropCellPositionGenerator_EnsureInitialized() {
RaceTrackRandomDropCellPositionGenerator_classInit.Ensure(func() {
RaceTrackRandomDropCellPositionGenerator_SINGLETON = NewRaceTrackRandomDropCellPositionGenerator()
})
}
func RaceTrackRandomDropCellPositionGenerator_SINGLETON_Access() **RaceTrackRandomDropCellPositionGenerator { RaceTrackRandomDropCellPositionGenerator_EnsureInitialized(); return &RaceTrackRandomDropCellPositionGenerator_SINGLETON }
