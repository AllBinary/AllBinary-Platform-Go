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

type MyCanvas struct {
javaDesktopSelf any

    Canvas
    LockObject *SynchObject
    LogUtil *LogUtil
    CommonStrings *CommonStrings
    CanvasStrings *CanvasStrings
    StringUtil *StringUtil
    DisplayInfo *DisplayInfoSingleton
    Name string
    ChildNameList IBasicArrayList
    CommandStack *ABStack[any]
    CommandListener CommandListener
    Paused bool
    TouchME *TouchJ2ME
}

// Implements DisplayableInterface, MyCommandInterface

// The Java class MyCanvas has subclasses so its variables are this interface
type IMyCanvas interface {
    ICanvas
    MyCanvas_() *MyCanvas
    GetWidth() int
    GetHeight() int
    SetFullScreenMode(mode bool)
    SizeChanged(w int, h int)
    GetCommandStack() *ABStack[any]
    IsCommand(command ICommand) bool
    AddCommand(command ICommand)
    RemoveCommand(command ICommand)
    RemoveAllCommands()
    SetCommandListener(l CommandListener)
    GetCustomCommandListener() CommandListener
    IsPaused() bool
    RemovePauseCommand()
    Pause()
    UnPause()
    Process()
    Paint(graphics IGraphics)
    Draw_Java(graphics IGraphics)
    HasChild(displayable IMyCanvas) bool
    Destroy()
    SetPaused(isPaused bool)
    KeyPressedByDevice(keyCode int, deviceId int)
    KeyRepeatedByDevice(keyCode int, deviceId int)
    KeyReleasedByDevice(keyCode int, deviceId int)
    PointerDragged(x int, y int)
    PointerPressed(x int, y int)
    PointerReleased(x int, y int)
    NextSong(nextSongSound ISound, leftVolume int, rightVolume int)
}

func (this *MyCanvas) MyCanvas_() *MyCanvas {
    return this
}


func (this *MyCanvas) initFields() {
    this.LockObject = NewSynchObject()
    this.LogUtil = LogUtil_GetInstance()
    this.CommonStrings = CommonStrings_GetInstance()
    this.CanvasStrings = CanvasStrings_GetInstance()
    this.StringUtil = StringUtil_GetInstance()
    this.DisplayInfo = DisplayInfoSingleton_GetInstance()
    
    
    
    this.CommandListener = (*NullCommandListener_NULL_COMMAND_LISTENER_Access())
    
    this.TouchME = NewTouchJ2ME()
}


func NewMyCanvas(name string, childNameList IBasicArrayList) *MyCanvas {
childNameList = JavaDesktopDynamic(childNameList)

javaObject := new(MyCanvas)
 return JavaInit_NewMyCanvas(javaObject, javaObject, name, childNameList) }
func JavaInit_NewMyCanvas(this *MyCanvas, javaSelf any, name string, childNameList IBasicArrayList) *MyCanvas {
this.javaDesktopSelf = javaSelf

childNameList = JavaDesktopDynamic(childNameList)

    
    JavaInit_NewCanvas(&this.Canvas, javaSelf)
    this.initFields()
        this.LogUtil.PutF(this.CommonStrings.CONSTRUCTOR, this, this.CommonStrings.CONSTRUCTOR)
        this.DisplayInfo.Update(this, this.CanvasStrings.CONSTRUCTOR)
        this.Name = name
        this.ChildNameList = childNameList
        this.CommandStack = StdUtil_GetInstance().CreateStack()
    return this
}


func (this *MyCanvas) GetWidth() int {
        return this.Canvas.GetWidth()
}


func (this *MyCanvas) GetHeight() int {
        return this.Canvas.GetHeight()
}


func (this *MyCanvas) SetFullScreenMode(mode bool) {
        this.Canvas.SetFullScreenMode(mode)
        this.DisplayInfo.Update(this, this.CanvasStrings.SET_FULL_SCREEN_MODE)
}


func (this *MyCanvas) SizeChanged(w int, h int) {
        this.DisplayInfo.Update(this, this.CanvasStrings.SIZE_CHANGED)
}


func (this *MyCanvas) GetCommandStack() *ABStack[any] {
        return this.CommandStack
}


func (this *MyCanvas) IsCommand(command ICommand) bool {
command = JavaDesktopDynamic(command)

        { // synchronized (this.LockObject)
            return this.CommandStack.Contains(command)
        }
    panic("unreachable")
}


func (this *MyCanvas) AddCommand(command ICommand) {
command = JavaDesktopDynamic(command)

        { // synchronized (this.LockObject)
            if !this.CommandStack.Contains(command) {
                this.CommandStack.Push(command)
                this.Canvas.AddCommand(command)
            }
        }
}


func (this *MyCanvas) RemoveCommand(command ICommand) {
command = JavaDesktopDynamic(command)

        { // synchronized (this.LockObject)
            this.CommandStack.RemoveElement(command)
            this.Canvas.RemoveCommand(command)
        }
}


func (this *MyCanvas) RemoveAllCommands() {
        { // synchronized (this.LockObject)
            var size int = this.CommandStack.Size(); _ = size
            for index := int(0); index < size; index++ {
                this.Canvas.RemoveCommand(func() ICommand { value := any(this.CommandStack.Pop()); if value == nil { var zero ICommand; return zero }; return value.(ICommand) }())
            }
        }
}


func (this *MyCanvas) SetCommandListener(l CommandListener) {
l = JavaDesktopDynamic(l)

        this.Canvas.SetCommandListener(l)
        this.CommandListener = l
}


func (this *MyCanvas) GetCustomCommandListener() CommandListener {
        return this.CommandListener
}


func (this *MyCanvas) IsPaused() bool {
        { // synchronized (this.LockObject)
            return this.Paused
        }
    panic("unreachable")
}


func (this *MyCanvas) RemovePauseCommand() {
        this.RemoveCommand(MyCommandsFactory_GetInstance().PAUSE_COMMAND)
}


func (this *MyCanvas) Pause() {
        { // synchronized (this.LockObject)
            this.LogUtil.PutF(this.CommonStrings.START, this, this.CanvasStrings.PAUSE)
            this.RemovePauseCommand()
            JavaDesktopDynamic[IMyCanvas](this).AddCommand(MyCommandsFactory_GetInstance().RESUME_COMMAND)
            this.SetPaused(true)
        }
}


func (this *MyCanvas) UnPause() {
        { // synchronized (this.LockObject)
            this.LogUtil.PutF(this.CommonStrings.START, this, this.CanvasStrings.UN_PAUSE)
            this.RemoveCommand(MyCommandsFactory_GetInstance().RESUME_COMMAND)
            JavaDesktopDynamic[IMyCanvas](this).AddCommand(MyCommandsFactory_GetInstance().PAUSE_COMMAND)
            this.SetPaused(false)
        }
}


// throws Exception
func (this *MyCanvas) Process() {
        this.DisplayInfo.Process()
}


func (this *MyCanvas) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

}


func (this *MyCanvas) Draw_Java(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

}


func (this *MyCanvas) HasChild(displayable IMyCanvas) bool {
displayable = JavaDesktopDynamic(displayable)

        return this.ChildNameList.Contains(displayable.MyCanvas_().Name)
}


func (this *MyCanvas) Destroy() {
        this.LogUtil.PutF("Destroyed MyCanvas", this, "destroy")
}


func (this *MyCanvas) SetPaused(isPaused bool) {
        this.Paused = isPaused
}


func (this *MyCanvas) KeyPressedByDevice(keyCode int, deviceId int) {
}


func (this *MyCanvas) KeyRepeatedByDevice(keyCode int, deviceId int) {
}


func (this *MyCanvas) KeyReleasedByDevice(keyCode int, deviceId int) {
}


func (this *MyCanvas) PointerDragged(x int, y int) {
        this.TouchME.PointerDragged(x, y)
}


func (this *MyCanvas) PointerPressed(x int, y int) {
        this.TouchME.PointerPressed(x, y)
}


func (this *MyCanvas) PointerReleased(x int, y int) {
        this.TouchME.PointerReleased(x, y)
}


func (this *MyCanvas) NextSong(nextSongSound ISound, leftVolume int, rightVolume int) {
nextSongSound = JavaDesktopDynamic(nextSongSound)

}

func (this *MyCanvas) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *MyCanvas) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
