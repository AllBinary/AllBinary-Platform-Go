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

type TestingInputSingleton struct {
    AllBinaryGameLayer
    InputProcessorArray []IGameInputProcessor
    TestInputPaintable PaintableInterface
}

// Implements GameInputInterface

var TestingInputSingleton_Instance *TestingInputSingleton = NewTestingInputSingleton()

func (this *TestingInputSingleton) initFields() {
    this.InputProcessorArray = make([]IGameInputProcessor, InputFactory_GetInstance().MAX)
    this.TestInputPaintable = NullPaintable_GetInstance()
}


func TestingInputSingleton_GetInstance() *TestingInputSingleton {
        return TestingInputSingleton_Instance
}


func NewTestingInputSingleton() *TestingInputSingleton {
    this := &TestingInputSingleton{}
        this.AllBinaryGameLayer = *NewAllBinaryGameLayer(StringUtil_GetInstance().EMPTY_STRING, RectangleFactory_SINGLETON, ViewPosition_GetInstanceD())
        this.initFields()
        GameInputProcessorUtil_Init(this.InputProcessorArray)
    return this
}


func (this *TestingInputSingleton) InitInputProcessors() {
}


func (this *TestingInputSingleton) InitInputProcessorsForTestInput(aTestInputInterface TestInputInterface) {
        var testInputInterface TestInputInterface = aTestInputInterface; _ = testInputInterface
        this.TestInputPaintable = testInputInterface
        this.InputProcessorArray[Canvas_UP] = NewTestingInputSingleton_Anonymous1(this, testInputInterface, NewGameInputProcessor())
        this.InputProcessorArray[Canvas_DOWN] = NewTestingInputSingleton_Anonymous2(this, testInputInterface, NewGameInputProcessor())
        this.InputProcessorArray[Canvas_LEFT] = NewTestingInputSingleton_Anonymous3(this, testInputInterface, NewGameInputProcessor())
        this.InputProcessorArray[Canvas_RIGHT] = NewTestingInputSingleton_Anonymous4(this, testInputInterface, NewGameInputProcessor())
        this.InputProcessorArray[Canvas_KEY_NUM7] = NewTestingInputSingleton_Anonymous5(this, testInputInterface, NewGameInputProcessor())
        this.InputProcessorArray[Canvas_KEY_NUM9] = NewTestingInputSingleton_Anonymous6(this, testInputInterface, NewGameInputProcessor())
        GameInputProcessorUtil_Init(this.InputProcessorArray)
}


// throws Exception
// synchronized
func (this *TestingInputSingleton) ProcessInputList(allbinaryLayerManager IAllBinaryLayerManager, list IBasicArrayList) {
        var key int = 0; _ = key
        var gameKeyEvent *GameKeyEvent; _ = gameKeyEvent
        var size int = list.Size(); _ = size
        for index := int(0); index < size; index++ {
            gameKeyEvent = (func() *GameKeyEvent { value := any(list.BasicArrayList_().ObjectArray[index]); if value == nil { var zero *GameKeyEvent; return zero }; return value.(*GameKeyEvent) }())
            key = gameKeyEvent.GetKey()
            this.InputProcessorArray[key].ProcessEvent(allbinaryLayerManager, GameKeyEvent_NONE)
        }
}


// throws Exception
// synchronized
func (this *TestingInputSingleton) ProcessInput(allbinaryLayerManager IAllBinaryLayerManager) {
        this.ProcessInputList(allbinaryLayerManager, this.GetGameKeyEventList())
        this.GetGameKeyEventList().Clear()
}


func (this *TestingInputSingleton) Paint(graphics IGraphics) {
        this.TestInputPaintable.Paint(graphics)
}


func (this *TestingInputSingleton) ImplmentsGameInputInterface() bool {
        return true
}

// Java anonymous class body: new GameInputProcessor() { ... }
type TestingInputSingleton_Anonymous1 struct {
    GameInputProcessor
    Outer *TestingInputSingleton
    jcapture_testInputInterface TestInputInterface
}

func NewTestingInputSingleton_Anonymous1(outer *TestingInputSingleton, jcapture_testInputInterface TestInputInterface, base *GameInputProcessor) *TestingInputSingleton_Anonymous1 {
    this := &TestingInputSingleton_Anonymous1{}
    this.GameInputProcessor = *base
    this.Outer = outer
    this.jcapture_testInputInterface = jcapture_testInputInterface
    return this
}

        // throws Exception
        func (jself *TestingInputSingleton_Anonymous1) ProcessEvent(allbinaryLayerManager IAllBinaryLayerManager, gameKeyEvent *GameKeyEvent) {
            this := jself.Outer
            _ = this
            testInputInterface := jself.jcapture_testInputInterface
            _ = testInputInterface
                testInputInterface.Up()
        }

// Java anonymous class body: new GameInputProcessor() { ... }
type TestingInputSingleton_Anonymous2 struct {
    GameInputProcessor
    Outer *TestingInputSingleton
    jcapture_testInputInterface TestInputInterface
}

func NewTestingInputSingleton_Anonymous2(outer *TestingInputSingleton, jcapture_testInputInterface TestInputInterface, base *GameInputProcessor) *TestingInputSingleton_Anonymous2 {
    this := &TestingInputSingleton_Anonymous2{}
    this.GameInputProcessor = *base
    this.Outer = outer
    this.jcapture_testInputInterface = jcapture_testInputInterface
    return this
}

        // throws Exception
        func (jself *TestingInputSingleton_Anonymous2) ProcessEvent(allbinaryLayerManager IAllBinaryLayerManager, gameKeyEvent *GameKeyEvent) {
            this := jself.Outer
            _ = this
            testInputInterface := jself.jcapture_testInputInterface
            _ = testInputInterface
                testInputInterface.Down()
        }

// Java anonymous class body: new GameInputProcessor() { ... }
type TestingInputSingleton_Anonymous3 struct {
    GameInputProcessor
    Outer *TestingInputSingleton
    jcapture_testInputInterface TestInputInterface
}

func NewTestingInputSingleton_Anonymous3(outer *TestingInputSingleton, jcapture_testInputInterface TestInputInterface, base *GameInputProcessor) *TestingInputSingleton_Anonymous3 {
    this := &TestingInputSingleton_Anonymous3{}
    this.GameInputProcessor = *base
    this.Outer = outer
    this.jcapture_testInputInterface = jcapture_testInputInterface
    return this
}

        // throws Exception
        func (jself *TestingInputSingleton_Anonymous3) ProcessEvent(allbinaryLayerManager IAllBinaryLayerManager, gameKeyEvent *GameKeyEvent) {
            this := jself.Outer
            _ = this
            testInputInterface := jself.jcapture_testInputInterface
            _ = testInputInterface
                testInputInterface.Left()
        }

// Java anonymous class body: new GameInputProcessor() { ... }
type TestingInputSingleton_Anonymous4 struct {
    GameInputProcessor
    Outer *TestingInputSingleton
    jcapture_testInputInterface TestInputInterface
}

func NewTestingInputSingleton_Anonymous4(outer *TestingInputSingleton, jcapture_testInputInterface TestInputInterface, base *GameInputProcessor) *TestingInputSingleton_Anonymous4 {
    this := &TestingInputSingleton_Anonymous4{}
    this.GameInputProcessor = *base
    this.Outer = outer
    this.jcapture_testInputInterface = jcapture_testInputInterface
    return this
}

        // throws Exception
        func (jself *TestingInputSingleton_Anonymous4) ProcessEvent(allbinaryLayerManager IAllBinaryLayerManager, gameKeyEvent *GameKeyEvent) {
            this := jself.Outer
            _ = this
            testInputInterface := jself.jcapture_testInputInterface
            _ = testInputInterface
                testInputInterface.Right()
        }

// Java anonymous class body: new GameInputProcessor() { ... }
type TestingInputSingleton_Anonymous5 struct {
    GameInputProcessor
    Outer *TestingInputSingleton
    jcapture_testInputInterface TestInputInterface
}

func NewTestingInputSingleton_Anonymous5(outer *TestingInputSingleton, jcapture_testInputInterface TestInputInterface, base *GameInputProcessor) *TestingInputSingleton_Anonymous5 {
    this := &TestingInputSingleton_Anonymous5{}
    this.GameInputProcessor = *base
    this.Outer = outer
    this.jcapture_testInputInterface = jcapture_testInputInterface
    return this
}

        // throws Exception
        func (jself *TestingInputSingleton_Anonymous5) ProcessEvent(allbinaryLayerManager IAllBinaryLayerManager, gameKeyEvent *GameKeyEvent) {
            this := jself.Outer
            _ = this
            testInputInterface := jself.jcapture_testInputInterface
            _ = testInputInterface
                testInputInterface.StrafeLeft()
        }

// Java anonymous class body: new GameInputProcessor() { ... }
type TestingInputSingleton_Anonymous6 struct {
    GameInputProcessor
    Outer *TestingInputSingleton
    jcapture_testInputInterface TestInputInterface
}

func NewTestingInputSingleton_Anonymous6(outer *TestingInputSingleton, jcapture_testInputInterface TestInputInterface, base *GameInputProcessor) *TestingInputSingleton_Anonymous6 {
    this := &TestingInputSingleton_Anonymous6{}
    this.GameInputProcessor = *base
    this.Outer = outer
    this.jcapture_testInputInterface = jcapture_testInputInterface
    return this
}

        // throws Exception
        func (jself *TestingInputSingleton_Anonymous6) ProcessEvent(allbinaryLayerManager IAllBinaryLayerManager, gameKeyEvent *GameKeyEvent) {
            this := jself.Outer
            _ = this
            testInputInterface := jself.jcapture_testInputInterface
            _ = testInputInterface
                testInputInterface.StrafeRight()
        }

