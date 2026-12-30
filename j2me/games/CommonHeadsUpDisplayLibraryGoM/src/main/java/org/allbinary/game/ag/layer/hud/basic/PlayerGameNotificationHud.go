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

package ag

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

type PlayerGameNotificationHud struct {
javaDesktopSelf any

    GameNotificationHud
    GameTickTimeDelayHelper *GameTickTimeDelayHelper
    EMPTY_STRING string
    DisplayInfo *DisplayInfoSingleton
    TimeDelayHelper ITimeDelayHelper
    CircularIndexUtil *CircularIndexUtil
    GameNotification *GameNotification
    PermanentGameNotification *GameNotification
    SetAndRemoveProcessor IProcessor
    NextUnremoveableProcessor IProcessor
    Processor IProcessor
    PERMANENT_GAME_NOTIFICATION string
    LastString string
    String_ string
    Point *CustomGPoint
    Width int
}

// Implements UpdateMyFontInterface

// The Java class PlayerGameNotificationHud has subclasses so its variables are this interface
type IPlayerGameNotificationHud interface {
    IGameNotificationHud
    PlayerGameNotificationHud_() *PlayerGameNotificationHud
    UpdateMeasurement(graphics IGraphics)
    GetPoint(x int, y int) IGPoint
    Add(string_ string, seconds int, basicColor *BasicColor, permanent bool)
    ProcessTick()
    SetAndRemove()
    SetAndRemoveProcess()
    SetNextUnremoveable()
    SetNextUnremoveableProcess()
    Clear()
    Paint(graphics IGraphics)
}

func (this *PlayerGameNotificationHud) PlayerGameNotificationHud_() *PlayerGameNotificationHud {
    return this
}


func (this *PlayerGameNotificationHud) initFields() {
    this.GameTickTimeDelayHelper = GameTickTimeDelayHelperFactory_GetInstance()
    this.EMPTY_STRING = StringUtil_GetInstance().EMPTY_STRING
    this.DisplayInfo = DisplayInfoSingleton_GetInstance()
    this.TimeDelayHelper = NewTimeDelayHelper(0)
    
    this.GameNotification = NewGameNotification()
    this.PermanentGameNotification = NewGameNotification()
    this.SetAndRemoveProcessor = NewSetAndRemoveProcessor(this)
    this.NextUnremoveableProcessor = NewNextUnremoveableProcessor(this)
    this.Processor = Processor_GetInstance()
    this.PERMANENT_GAME_NOTIFICATION = "Permanent Game Notification: "
    this.LastString = StringUtil_GetInstance().EMPTY_STRING
    this.String_ = this.EMPTY_STRING
    this.Point = (*CustomGPoint_NULL_CUSTOM_POINT_Access())
    
}


func NewPlayerGameNotificationHud(location int, direction int, bufferZone int, basicColor *BasicColor) *PlayerGameNotificationHud {
javaObject := new(PlayerGameNotificationHud)
 return JavaInit_NewPlayerGameNotificationHud(javaObject, javaObject, location, direction, bufferZone, basicColor) }
func JavaInit_NewPlayerGameNotificationHud(this *PlayerGameNotificationHud, javaSelf any, location int, direction int, bufferZone int, basicColor *BasicColor) *PlayerGameNotificationHud {
this.javaDesktopSelf = javaSelf

    
        JavaInit_NewGameNotificationHud(&this.GameNotificationHud, javaSelf, location, direction, bufferZone, basicColor)
        this.initFields()
        this.CircularIndexUtil = CircularIndexUtil_CreateInstance(0)
        var gameNotificationEventHandler *GameNotificationEventHandler = GameNotificationEventHandler_GetInstance(); _ = gameNotificationEventHandler
        gameNotificationEventHandler.RemoveAllListeners()
        gameNotificationEventHandler.AddListenerInterface(this)
    return this
}


func (this *PlayerGameNotificationHud) UpdateMeasurement(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            var logUtil *LogUtil = LogUtil_GetInstance(); _ = logUtil
            var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
            logUtil.Put(commonStrings.EXCEPTION, this, commonStrings.UPDATE, e)
                }
            }()
            this.GameNotificationHud.UpdateMeasurement(graphics)
            var font IFont = graphics.GetFont(); _ = font
            this.Width = font.StringWidth(this.String_)
            this.Processor.Process()
            this.Processor = Processor_GetInstance()
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *PlayerGameNotificationHud) GetPoint(x int, y int) IGPoint {
        this.Point = CustomGPoint_GetInstance3(0, 0)
        this.Point.SetX(x)
        this.Point.SetY(y)
        return this.Point
}


func (this *PlayerGameNotificationHud) Add(string_ string, seconds int, basicColor *BasicColor, permanent bool) {
        if permanent {
            if this.LastString != string_ {
                this.LastString = string_
                this.LogUtil.PutF(JavaDesktopString(NewStringMaker().Append(this.PERMANENT_GAME_NOTIFICATION).Append(string_)), this, this.CommonStrings.ADD)
            }
            this.PermanentGameNotification.Add(string_, seconds, basicColor)
            this.CircularIndexUtil.SetSize(this.PermanentGameNotification.GetSize())
        } else {
            this.GameNotification.Add(string_, seconds, basicColor)
        }
}


// throws Exception
func (this *PlayerGameNotificationHud) ProcessTick() {
        if this.TimeDelayHelper.IsTime(this.GameTickTimeDelayHelper.StartTime) {
            var gameAdState *GameAdState = GameAdStateFactory_GetInstance().GetCurrentInstance(); _ = gameAdState
            if gameAdState.IsShowingAtLocation(this.GetLocation()) {
                this.OffsetY = -54
            } else {
                this.OffsetY = 0
            }
            if this.GameNotification.GetSize() > 0 {
                this.SetAndRemove()
            } else if this.PermanentGameNotification.GetSize() > 0 {
                this.SetNextUnremoveable()
            } else {
                this.String_ = this.EMPTY_STRING
            }
        }
}


// throws Exception
func (this *PlayerGameNotificationHud) SetAndRemove() {
        this.String_ = func() string { value := any(this.GameNotification.StringList.RemoveAt(0)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.Processor = this.SetAndRemoveProcessor
        this.MyFontProcessor = this.UpdateMyFontProcessor
}


// throws Exception
func (this *PlayerGameNotificationHud) SetAndRemoveProcess() {
        JavaDesktopDynamic[IBasicHud](this).SetX((this.DisplayInfo.GetLastWidth() - this.Width) >> 1)
        this.Point.SetX(this.GetX())
        this.Point.SetY(this.GetY())
        var time int = func() int { value := any(this.GameNotification.TimeList.RemoveAt(0)); if value == nil { var zero int; return zero }; return value.(int) }(); _ = time
        var iTime int = int(time) * 1000; _ = iTime
        if iTime == 0 {
            iTime = 500
        }
        this.TimeDelayHelper.TimeDelayHelper_().Delay = iTime
        this.SetBasicColorP(func() *BasicColor { value := any(this.GameNotification.ColorList.RemoveAt(0)); if value == nil { var zero *BasicColor; return zero }; return value.(*BasicColor) }())
}


// throws Exception
func (this *PlayerGameNotificationHud) SetNextUnremoveable() {
        var index int = this.CircularIndexUtil.GetIndex(); _ = index
        this.String_ = func() string { value := any(this.PermanentGameNotification.StringList.BasicArrayList_().ObjectArray[index]); if value == nil { var zero string; return zero }; return value.(string) }()
        this.Processor = this.NextUnremoveableProcessor
        this.MyFontProcessor = this.UpdateMyFontProcessor
}


// throws Exception
func (this *PlayerGameNotificationHud) SetNextUnremoveableProcess() {
        var index int = this.CircularIndexUtil.GetIndex(); _ = index
        JavaDesktopDynamic[IBasicHud](this).SetX((this.DisplayInfo.GetLastWidth() - this.Width) >> 1)
        this.Point.SetX(this.GetX())
        this.Point.SetY(this.GetY())
        var time int = func() int { value := any(this.PermanentGameNotification.TimeList.BasicArrayList_().ObjectArray[index]); if value == nil { var zero int; return zero }; return value.(int) }(); _ = time
        this.TimeDelayHelper.TimeDelayHelper_().Delay = int(time) * 1000
        this.SetBasicColorP(func() *BasicColor { value := any(this.PermanentGameNotification.ColorList.BasicArrayList_().ObjectArray[index]); if value == nil { var zero *BasicColor; return zero }; return value.(*BasicColor) }())
        this.CircularIndexUtil.Next()
}


func (this *PlayerGameNotificationHud) Clear() {
        this.GameNotification.Clear()
        this.PermanentGameNotification.Clear()
}


func (this *PlayerGameNotificationHud) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        this.MyFontProcessor.Process(graphics)
        this.GameNotificationHud.PaintString(graphics, this.String_)
}

func (this *PlayerGameNotificationHud) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *PlayerGameNotificationHud) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
