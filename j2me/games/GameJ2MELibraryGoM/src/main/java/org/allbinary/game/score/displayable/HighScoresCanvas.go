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

type HighScoresCanvas struct {
    GameCommandCanvas
    Paintable IPaintable
    HighScoreCommandsFactory *HighScoreCommandsFactory
    WaitPaintable *SimpleTextPaintable
    HighScoresPaintable *HighScoresPaintable
    HighScoresFactoryInterface HighScoresFactoryInterface
    ColorFillPaintable IColorFillBasePaintable
    HighScoresHelper IHighScoresHelperBase
    GameInfo *GameInfo
    HighScoresCanvasInputProcessor IHighScoresCanvasInputProcessor
    CurrentCommand ICommand
    HasPainted bool
}

// Implements HighScoresResultsListener

var HighScoresCanvas_NAME string = "HighScoresCanvas"

func (this *HighScoresCanvas) initFields() {
    this.Paintable = NullPaintable_GetInstance()
    this.HighScoreCommandsFactory = HighScoreCommandsFactory_GetInstance()
    this.WaitPaintable = NewSimpleTextPaintable(this.CommonStrings.PLEASE_WAIT_FOR_SERVER, BasicColorFactory_GetInstance().WHITE)
    
    
    
    this.HighScoresHelper = NewHighScoresHelperBase()
    
    
    this.CurrentCommand = this.HighScoreCommandsFactory.HIGH_SCORE_COMMANDS[0]
    this.HasPainted = false
}


func NewHighScoresCanvas(commandListener CommandListener, allBinaryGameLayerManager IAllBinaryGameLayerManager, gameInfo *GameInfo, paintable *HighScoresPaintable, highScoresFactoryInterface HighScoresFactoryInterface, highScoresCanvasInputProcessorFactoryInterface HighScoresCanvasInputProcessorFactoryInterface) *HighScoresCanvas {
commandListener = JavaDesktopDynamic(commandListener)

highScoresFactoryInterface = JavaDesktopDynamic(highScoresFactoryInterface)

highScoresCanvasInputProcessorFactoryInterface = JavaDesktopDynamic(highScoresCanvasInputProcessorFactoryInterface)

allBinaryGameLayerManager = JavaDesktopDynamic(allBinaryGameLayerManager)

javaObject := new(HighScoresCanvas)
 return JavaInit_NewHighScoresCanvas(javaObject, javaObject, commandListener, allBinaryGameLayerManager, gameInfo, paintable, highScoresFactoryInterface, highScoresCanvasInputProcessorFactoryInterface) }
func JavaInit_NewHighScoresCanvas(this *HighScoresCanvas, javaSelf any, commandListener CommandListener, allBinaryGameLayerManager IAllBinaryGameLayerManager, gameInfo *GameInfo, paintable *HighScoresPaintable, highScoresFactoryInterface HighScoresFactoryInterface, highScoresCanvasInputProcessorFactoryInterface HighScoresCanvasInputProcessorFactoryInterface) *HighScoresCanvas {
commandListener = JavaDesktopDynamic(commandListener)

highScoresFactoryInterface = JavaDesktopDynamic(highScoresFactoryInterface)

highScoresCanvasInputProcessorFactoryInterface = JavaDesktopDynamic(highScoresCanvasInputProcessorFactoryInterface)

allBinaryGameLayerManager = JavaDesktopDynamic(allBinaryGameLayerManager)

    
        JavaInit_NewGameCommandCanvas(&this.GameCommandCanvas, javaSelf, commandListener, HighScoresCanvas_NAME, allBinaryGameLayerManager.GetBackgroundBasicColor(), allBinaryGameLayerManager.GetForegroundBasicColor())
        this.initFields()
        this.LogUtil.PutF(this.CommonStrings.START, this, this.CommonStrings.CONSTRUCTOR)
        this.HighScoresPaintable = paintable
        this.HighScoresFactoryInterface = highScoresFactoryInterface
        this.HighScoresCanvasInputProcessor = highScoresCanvasInputProcessorFactoryInterface.GetInstance(this)
        this.GameInfo = gameInfo
        this.WaitPaintable.SetBasicColorP(allBinaryGameLayerManager.GetForegroundBasicColor())
        this.GetHighScoresPaintable().SetBasicColorP(allBinaryGameLayerManager.GetForegroundBasicColor())
        this.ColorFillPaintable = ColorFillPaintableFactory_GetInstance().GetInstance(allBinaryGameLayerManager.GetBackgroundBasicColor(), false)
        if len(this.HighScoresHelper.GetHighScoresArray()) == len(NoHighScoresFactory_GetInstance().NO_HIGH_SCORES) {
            this.SetPaintable(this.WaitPaintable)
        } else {
            this.LogUtil.PutF("Show HighScores that are already loaded", this, this.CommonStrings.CONSTRUCTOR)
            this.UpdateCommand(this.CurrentCommand)
            this.SetPaintable(this.GetHighScoresPaintable())
        }
        SecondaryThreadPool_GetInstance().RunTask(NewHighScoreRunnable(this))
    return this
}


func (this *HighScoresCanvas) InitCommands(cmdListener CommandListener) {
cmdListener = JavaDesktopDynamic(cmdListener)

        this.RemoveAllCommands()
        JavaDesktopDynamic[IMyCanvas](this).AddCommand(GameCommandsFactory_GetInstance().CLOSE_AND_SHOW_GAME_CANVAS)
        this.SetCommandListener(cmdListener)
}


func (this *HighScoresCanvas) Open() {
        this.GameCommandCanvas.Open()
        this.HighScoresCanvasInputProcessor.Open()
}


// throws Exception
func (this *HighScoresCanvas) Close() {
        this.GameCommandCanvas.Close()
        this.HighScoresCanvasInputProcessor.Close()
}


func (this *HighScoresCanvas) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        this.ColorFillPaintable.Paint(graphics)
        this.Paintable.Paint(graphics)
        if this.WaitPaintable != this.Paintable {
            this.HighScoresCanvasInputProcessor.Paint(graphics)
        }
        this.GameCommandCanvas.Paint(graphics)
        this.HasPainted = true
}


func (this *HighScoresCanvas) ExecuteUpdate() {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.UPDATE, e)
                }
            }()
            this.HighScoresFactoryInterface.FetchHighScores(this.GetGameInfo(), this)
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *HighScoresCanvas) GetHighScoresPaintable() *HighScoresPaintable {
        return this.HighScoresPaintable
}


func (this *HighScoresCanvas) SetHighScoresArray(highScoresArray []IHighScores) {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.UPDATE, e)
                }
            }()
            if highScoresArray != nil {
                this.LogUtil.PutF(JavaDesktopString(NewStringMaker().Append(this.CommonStrings.START).Appendint(len(highScoresArray))), this, "setHighScoresArray")
            } else {
                this.LogUtil.PutF(this.CommonStrings.START, this, "setHighScoresArray")
            }
            this.HighScoresHelper.SetHighScoresArray(highScoresArray)
            this.UpdateCommand(this.CurrentCommand)
            this.SetPaintable(this.GetHighScoresPaintable())
            return
        }(); tryControl1 == 1 {
            return
        }
}


// throws Exception
func (this *HighScoresCanvas) UpdateCommand(command ICommand) {
command = JavaDesktopDynamic(command)

        this.LogUtil.PutF(JavaDesktopString(NewStringMaker().Append(this.CommonStrings.START).Append(this.StringUtil.ToString(command))), this, this.CommonStrings.UPDATE)
        var gameCommandsFactory *GameCommandsFactory = GameCommandsFactory_GetInstance(); _ = gameCommandsFactory
        if this.HighScoreCommandsFactory.IsHighScoreCommand(command) {
            var index int = this.HighScoreCommandsFactory.GetIndex(command); _ = index
            var nextIndex int = index + 1; _ = nextIndex
            var highScoresArray []IHighScores = this.HighScoresHelper.GetHighScoresArray(); _ = highScoresArray
            if nextIndex >= len(highScoresArray) {
                nextIndex = 0
            }
            if len(highScoresArray) > 0 {
                this.GetHighScoresPaintable().SetHighScores(highScoresArray[index])
            } else {
                this.GetHighScoresPaintable().SetHighScores(NullHighScoresSingletonFactory_GetInstance())
            }
            if (int32(index) != int32(nextIndex)) {
                this.RemoveAllCommands()
                JavaDesktopDynamic[IMyCanvas](this).AddCommand(gameCommandsFactory.CLOSE_AND_SHOW_GAME_CANVAS)
                JavaDesktopDynamic[IMyCanvas](this).AddCommand(this.HighScoreCommandsFactory.HIGH_SCORE_COMMANDS[nextIndex])
            }
        }
        this.CurrentCommand = command
        this.Close()
        this.GameCommandCanvas.InitMenu()
        this.Open()
        this.RepaintBehavior.OnChangeRepaint(this)
}


func (this *HighScoresCanvas) GetGameInfo() *GameInfo {
        return this.GameInfo
}


func (this *HighScoresCanvas) SetPaintable(paintable IPaintable) {
paintable = JavaDesktopDynamic(paintable)

        this.Paintable = paintable
        this.RepaintBehavior.OnChangeRepaint(this)
}
