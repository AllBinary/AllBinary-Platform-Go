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

type NullGameCanvas struct {
    AllBinaryGameCanvas
    RunningNull bool
}

var NullGameCanvas_Instance any 
var NullGameCanvas_NO_GAME string = "No Background Game"
var NullGameCanvas_TYPE int = 1

func (this *NullGameCanvas) initFields() {
    this.RunningNull = true
}


func NullGameCanvas_CreateNull() *NullGameCanvas {
NullGameCanvas_EnsureInitialized()

        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 *NullGameCanvas) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            LogUtil_GetInstance().Put(CommonStrings_GetInstance().EXCEPTION, "NullGameCanvas", CommonStrings_GetInstance().GET_INSTANCE, e)
            panic(errors.New(fmt.Sprint()))
                }
            }()
            tryControl1, tryResult1 = 1, NewNullGameCanvas(AllBinaryGameLayerManager_GetNullInstance()); return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
    panic("unreachable")
}


func NullGameCanvas_GetInstance() *NullGameCanvas {
NullGameCanvas_EnsureInitialized()

        if (*NullGameCanvas_Instance_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*NullGameCanvas_Instance_Access()) = NullGameCanvas_CreateNull()
        }
        return func() *NullGameCanvas { value := any((*NullGameCanvas_Instance_Access())); if value == nil { var zero *NullGameCanvas; return zero }; return value.(*NullGameCanvas) }()
}


// throws Exception
func NullGameCanvas_CreateCanvas(gameLayerManager IAllBinaryGameLayerManager) *NullGameCanvas {
gameLayerManager = JavaDesktopDynamic(gameLayerManager)

NullGameCanvas_EnsureInitialized()

        var nullGameCanvas *NullGameCanvas = NewNullGameCanvas(gameLayerManager); _ = nullGameCanvas
        nullGameCanvas.SetInitialized(true)
        nullGameCanvas.SetTitle(NullGameCanvas_NO_GAME)
        return nullGameCanvas
}


func NewNullGameCanvas(gameLayerManager IAllBinaryGameLayerManager) *NullGameCanvas {
gameLayerManager = JavaDesktopDynamic(gameLayerManager)

javaObject := new(NullGameCanvas)
 return JavaInit_NewNullGameCanvas(javaObject, javaObject, gameLayerManager) }
func JavaInit_NewNullGameCanvas(this *NullGameCanvas, javaSelf any, gameLayerManager IAllBinaryGameLayerManager) *NullGameCanvas {
gameLayerManager = JavaDesktopDynamic(gameLayerManager)

NullGameCanvas_EnsureInitialized()

    
        JavaInit_NewAllBinaryGameCanvas(&this.AllBinaryGameCanvas, javaSelf, (*NullCommandListener_NULL_COMMAND_LISTENER_Access()), gameLayerManager, NoHighScoresFactory_GetInstance(), (*BasicBuildGameInitializerFactory_NULL_BASE_BUILD_GMAE_INITIALIZER_FACTORY_Access()), false)
        this.initFields()
        this.AllBinaryGameCanvas.SetWait(1200)
    return this
}


func (this *NullGameCanvas) IsGameOver() bool {
        { // synchronized (this.LockObject)
            return false
        }
    panic("unreachable")
}


func (this *NullGameCanvas) SetRunning(running bool) {
        this.RunningNull = running
}


func (this *NullGameCanvas) IsRunning() bool {
        { // synchronized (this.LockObject)
            return this.RunningNull
        }
    panic("unreachable")
}


func (this *NullGameCanvas) Pause() {
        { // synchronized (this.LockObject)
            this.SetPaused(true)
        }
}


func (this *NullGameCanvas) UnPause() {
        { // synchronized (this.LockObject)
            this.SetPaused(false)
        }
}


func (this *NullGameCanvas) InitCommands(cmdListener CommandListener) {
cmdListener = JavaDesktopDynamic(cmdListener)

        this.RemoveAllCommands()
        this.SetCommandListener(cmdListener)
}


// throws Exception
func (this *NullGameCanvas) BuildGameInit(isProgress bool) {
}


func (this *NullGameCanvas) Draw_Java(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

}


func (this *NullGameCanvas) Run() {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.RUN, e)
                }
            }()
            this.LogUtil.PutF(this.CommonStrings.START_RUNNABLE, this, this.CommonStrings.RUN)
            this.LogUtil.PutF(this.CommonStrings.END_RUNNABLE, this, this.CommonStrings.RUN)
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *NullGameCanvas) GetType() int {
        return NullGameCanvas_TYPE
}

var NullGameCanvas_classInit JavaClassInit
func NullGameCanvas_EnsureInitialized() {
NullGameCanvas_classInit.Ensure(func() {
NullGameCanvas_Instance = NullUtil_GetInstance().NULL_OBJECT
})
}
func NullGameCanvas_Instance_Access() *any { NullGameCanvas_EnsureInitialized(); return &NullGameCanvas_Instance }
