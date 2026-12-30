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

type AllBinaryGameLayerManager struct {
javaDesktopSelf any

    AllBinaryLayerManager
    BackgroundBasicColor *BasicColor
    ForegroundBasicColor *BasicColor
    GameInfo *GameInfo
    PlayerGameInputCompositeInterface PlayerGameInputCompositeInterface
}

// The Java class AllBinaryGameLayerManager has subclasses so its variables are this interface
type IAllBinaryGameLayerManager interface {
    IAllBinaryLayerManager
    AllBinaryGameLayerManager_() *AllBinaryGameLayerManager
    GetLayerManager() IAllBinaryLayerManager
    Init()
    GetBackgroundBasicColor() *BasicColor
    SetBackgroundBasicColor(backgroundBasicColor *BasicColor)
    GetForegroundBasicColor() *BasicColor
    SetForegroundBasicColor(foregroundBasicColor *BasicColor)
    GetGameInfo() *GameInfo
    SetGameInfo(gameInfo *GameInfo)
    SetLayerProcessorList(list IBasicArrayList)
    SetPlayerGameInputCompositeInterface(playerGameInputCompositeInterface PlayerGameInputCompositeInterface)
    GetPlayerGameInputCompositeInterface() PlayerGameInputCompositeInterface
}

func (this *AllBinaryGameLayerManager) AllBinaryGameLayerManager_() *AllBinaryGameLayerManager {
    return this
}

var AllBinaryGameLayerManager_NULL_ALLBINARY_LAYER_MANAGER any 
var AllBinaryGameLayerManager_ID int 

func (this *AllBinaryGameLayerManager) initFields() {
    
    
    
    this.PlayerGameInputCompositeInterface = (*NullPlayerGameInputComposite_NULL_PLAYER_GAME_INPUT_COMPOSITE_Access())
}


func AllBinaryGameLayerManager_GetNullInstance() IAllBinaryGameLayerManager {
AllBinaryGameLayerManager_EnsureInitialized()

        if (*AllBinaryGameLayerManager_NULL_ALLBINARY_LAYER_MANAGER_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*AllBinaryGameLayerManager_NULL_ALLBINARY_LAYER_MANAGER_Access()) = NewAllBinaryGameLayerManager(BasicColorFactory_GetInstance().BLACK, BasicColorFactory_GetInstance().WHITE, (*GameInfo_NONE_Access()))
        }
        return func() IAllBinaryGameLayerManager { value := any((*AllBinaryGameLayerManager_NULL_ALLBINARY_LAYER_MANAGER_Access())); if value == nil { var zero IAllBinaryGameLayerManager; return zero }; return value.(IAllBinaryGameLayerManager) }()
}


func NewAllBinaryGameLayerManager(backgroundBasicColor *BasicColor, foregroundBasicColor *BasicColor, gameInfo *GameInfo) *AllBinaryGameLayerManager {
javaObject := new(AllBinaryGameLayerManager)
 return JavaInit_NewAllBinaryGameLayerManager(javaObject, javaObject, backgroundBasicColor, foregroundBasicColor, gameInfo) }
func JavaInit_NewAllBinaryGameLayerManager(this *AllBinaryGameLayerManager, javaSelf any, backgroundBasicColor *BasicColor, foregroundBasicColor *BasicColor, gameInfo *GameInfo) *AllBinaryGameLayerManager {
this.javaDesktopSelf = javaSelf

AllBinaryGameLayerManager_EnsureInitialized()

    
    JavaInit_NewAllBinaryLayerManager(&this.AllBinaryLayerManager, javaSelf)
    this.initFields()
        this.BackgroundBasicColor = backgroundBasicColor
        this.ForegroundBasicColor = foregroundBasicColor
        var itemColorFactory *ItemColorFactory = ItemColorFactory_GetInstance(); _ = itemColorFactory
        itemColorFactory.INVERT_PAINT = this.BackgroundBasicColor.IntValue()
        itemColorFactory.PAINT = this.ForegroundBasicColor.IntValue()
        this.GameInfo = gameInfo
    return this
}


func (this *AllBinaryGameLayerManager) GetLayerManager() IAllBinaryLayerManager {
        return this
}


func (this *AllBinaryGameLayerManager) Init() {
}


func (this *AllBinaryGameLayerManager) GetBackgroundBasicColor() *BasicColor {
        return this.BackgroundBasicColor
}


func (this *AllBinaryGameLayerManager) SetBackgroundBasicColor(backgroundBasicColor *BasicColor) {
        this.BackgroundBasicColor = backgroundBasicColor
        ItemColorFactory_GetInstance().INVERT_PAINT = this.BackgroundBasicColor.IntValue()
}


func (this *AllBinaryGameLayerManager) GetForegroundBasicColor() *BasicColor {
        return this.ForegroundBasicColor
}


func (this *AllBinaryGameLayerManager) SetForegroundBasicColor(foregroundBasicColor *BasicColor) {
        this.ForegroundBasicColor = foregroundBasicColor
        ItemColorFactory_GetInstance().PAINT = this.ForegroundBasicColor.IntValue()
}


func (this *AllBinaryGameLayerManager) GetGameInfo() *GameInfo {
        return this.GameInfo
}


func (this *AllBinaryGameLayerManager) SetGameInfo(gameInfo *GameInfo) {
        this.GameInfo = gameInfo
}


func (this *AllBinaryGameLayerManager) SetLayerProcessorList(list IBasicArrayList) {
list = JavaDesktopDynamic(list)

        var layerProcessorInterfaceArray []ILayerProcessor = make([]ILayerProcessor, list.Size()); _ = layerProcessorInterfaceArray
        var size int = len(layerProcessorInterfaceArray); _ = size
        for index := int(0); index < size; index++ {
            layerProcessorInterfaceArray[index] = func() ILayerProcessor { value := any(list.BasicArrayList_().ObjectArray[index]); if value == nil { var zero ILayerProcessor; return zero }; return value.(ILayerProcessor) }()
        }
        this.SetLayerProcessorArray(layerProcessorInterfaceArray)
}


func (this *AllBinaryGameLayerManager) SetPlayerGameInputCompositeInterface(playerGameInputCompositeInterface PlayerGameInputCompositeInterface) {
playerGameInputCompositeInterface = JavaDesktopDynamic(playerGameInputCompositeInterface)

        this.PlayerGameInputCompositeInterface = playerGameInputCompositeInterface
}


func (this *AllBinaryGameLayerManager) GetPlayerGameInputCompositeInterface() PlayerGameInputCompositeInterface {
        return this.PlayerGameInputCompositeInterface
}

var AllBinaryGameLayerManager_classInit JavaClassInit
func AllBinaryGameLayerManager_EnsureInitialized() {
AllBinaryGameLayerManager_classInit.Ensure(func() {
AllBinaryGameLayerManager_NULL_ALLBINARY_LAYER_MANAGER = NullUtil_GetInstance().NULL_OBJECT
AllBinaryGameLayerManager_ID = SmallIntegerSingletonFactory_GetInstance().GetAt(22)
})
}
func AllBinaryGameLayerManager_NULL_ALLBINARY_LAYER_MANAGER_Access() *any { AllBinaryGameLayerManager_EnsureInitialized(); return &AllBinaryGameLayerManager_NULL_ALLBINARY_LAYER_MANAGER }
func AllBinaryGameLayerManager_ID_Access() *int { AllBinaryGameLayerManager_EnsureInitialized(); return &AllBinaryGameLayerManager_ID }

func (this *AllBinaryGameLayerManager) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *AllBinaryGameLayerManager) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
