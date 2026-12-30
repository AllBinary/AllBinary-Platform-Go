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

type GameInputProcessor struct {
javaDesktopSelf any

}

// The Java class GameInputProcessor has subclasses so its variables are this interface
type IGameInputProcessor interface {
    GameInputProcessor_() *GameInputProcessor
    ProcessEvent(allbinaryLayerManager IAllBinaryLayerManager, gameKeyEvent *GameKeyEvent)
    ProcessReleasedEvent(allbinaryLayerManager IAllBinaryLayerManager, gameKeyEvent *GameKeyEvent)
    ProcessAnalog(allbinaryLayerManager IAllBinaryLayerManager, gameKeyEvent *GameKeyEvent, analogValue int)
    Process(allbinaryLayerManager IAllBinaryLayerManager, keyAsInteger int)
    ProcessReleased(allbinaryLayerManager IAllBinaryLayerManager, keyAsInteger int)
}

func (this *GameInputProcessor) GameInputProcessor_() *GameInputProcessor {
    return this
}

var GameInputProcessor_Instance IGameInputProcessor 


func GameInputProcessor_GetInstance() IGameInputProcessor {
GameInputProcessor_EnsureInitialized()

        return (*GameInputProcessor_Instance_Access())
}


func NewGameInputProcessor() *GameInputProcessor {
javaObject := new(GameInputProcessor)
 return JavaInit_NewGameInputProcessor(javaObject, javaObject) }
func JavaInit_NewGameInputProcessor(this *GameInputProcessor, javaSelf any) *GameInputProcessor {
this.javaDesktopSelf = javaSelf

GameInputProcessor_EnsureInitialized()

    
    return this
}


// throws Exception
func (this *GameInputProcessor) ProcessEvent(allbinaryLayerManager IAllBinaryLayerManager, gameKeyEvent *GameKeyEvent) {
allbinaryLayerManager = JavaDesktopDynamic(allbinaryLayerManager)

}


// throws Exception
func (this *GameInputProcessor) ProcessReleasedEvent(allbinaryLayerManager IAllBinaryLayerManager, gameKeyEvent *GameKeyEvent) {
allbinaryLayerManager = JavaDesktopDynamic(allbinaryLayerManager)

}


// throws Exception
func (this *GameInputProcessor) ProcessAnalog(allbinaryLayerManager IAllBinaryLayerManager, gameKeyEvent *GameKeyEvent, analogValue int) {
allbinaryLayerManager = JavaDesktopDynamic(allbinaryLayerManager)

}


// throws Exception
func (this *GameInputProcessor) Process(allbinaryLayerManager IAllBinaryLayerManager, keyAsInteger int) {
allbinaryLayerManager = JavaDesktopDynamic(allbinaryLayerManager)

}


// throws Exception
func (this *GameInputProcessor) ProcessReleased(allbinaryLayerManager IAllBinaryLayerManager, keyAsInteger int) {
allbinaryLayerManager = JavaDesktopDynamic(allbinaryLayerManager)

}

var GameInputProcessor_classInit JavaClassInit
func GameInputProcessor_EnsureInitialized() {
GameInputProcessor_classInit.Ensure(func() {
GameInputProcessor_Instance = NewGameInputProcessor()
})
}
func GameInputProcessor_Instance_Access() *IGameInputProcessor { GameInputProcessor_EnsureInitialized(); return &GameInputProcessor_Instance }

func (this *GameInputProcessor) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *GameInputProcessor) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
