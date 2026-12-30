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

type HighScoresCanvasInputProcessor struct {
javaDesktopSelf any

    PlayerGameInput
    HighScoresCanvas *HighScoresCanvas
}

// The Java class HighScoresCanvasInputProcessor has subclasses so its variables are this interface
type IHighScoresCanvasInputProcessor interface {
    IPlayerGameInput
    HighScoresCanvasInputProcessor_() *HighScoresCanvasInputProcessor
    Open()
    Close()
    OnPressGameKeyEvent(gameKeyEvent *GameKeyEvent)
    OnDownGameKeyEvent(gameKeyEvent *GameKeyEvent)
    OnUpGameKeyEvent(gameKeyEvent *GameKeyEvent)
    Paint(graphics IGraphics)
    GetHighScoresCanvas() *HighScoresCanvas
}

func (this *HighScoresCanvasInputProcessor) HighScoresCanvasInputProcessor_() *HighScoresCanvasInputProcessor {
    return this
}


func (this *HighScoresCanvasInputProcessor) initFields() {
    
}


func NewHighScoresCanvasInputProcessor(highScoresCanvas *HighScoresCanvas) *HighScoresCanvasInputProcessor {
javaObject := new(HighScoresCanvasInputProcessor)
 return JavaInit_NewHighScoresCanvasInputProcessor(javaObject, javaObject, highScoresCanvas) }
func JavaInit_NewHighScoresCanvasInputProcessor(this *HighScoresCanvasInputProcessor, javaSelf any, highScoresCanvas *HighScoresCanvas) *HighScoresCanvasInputProcessor {
this.javaDesktopSelf = javaSelf

    
        JavaInit_NewPlayerGameInput(&this.PlayerGameInput, javaSelf, NewBasicArrayListD(), NewBasicArrayListD(), -1)
        this.initFields()
        this.HighScoresCanvas = highScoresCanvas
    return this
}


func (this *HighScoresCanvasInputProcessor) Open() {
}


func (this *HighScoresCanvasInputProcessor) Close() {
}


func (this *HighScoresCanvasInputProcessor) OnPressGameKeyEvent(gameKeyEvent *GameKeyEvent) {
        { // synchronized (this.LockObject)
            this.PlayerGameInput.OnPressGameKeyEvent(gameKeyEvent)
            JavaDesktopDynamic[IGameInput](this).Update()
        }
}


func (this *HighScoresCanvasInputProcessor) OnDownGameKeyEvent(gameKeyEvent *GameKeyEvent) {
        { // synchronized (this.LockObject)
            this.PlayerGameInput.OnDownGameKeyEvent(gameKeyEvent)
            JavaDesktopDynamic[IGameInput](this).Update()
        }
}


func (this *HighScoresCanvasInputProcessor) OnUpGameKeyEvent(gameKeyEvent *GameKeyEvent) {
        { // synchronized (this.LockObject)
            this.PlayerGameInput.OnUpGameKeyEvent(gameKeyEvent)
            JavaDesktopDynamic[IGameInput](this).Update()
        }
}


func (this *HighScoresCanvasInputProcessor) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

}


func (this *HighScoresCanvasInputProcessor) GetHighScoresCanvas() *HighScoresCanvas {
        return this.HighScoresCanvas
}

func (this *HighScoresCanvasInputProcessor) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *HighScoresCanvasInputProcessor) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
