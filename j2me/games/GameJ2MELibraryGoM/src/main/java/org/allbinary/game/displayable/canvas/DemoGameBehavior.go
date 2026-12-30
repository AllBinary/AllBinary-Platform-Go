/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2022 AllBinary 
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

type DemoGameBehavior struct {
javaDesktopSelf any

    LogUtil *LogUtil
}

// The Java class DemoGameBehavior has subclasses so its variables are this interface
type IDemoGameBehavior interface {
    DemoGameBehavior_() *DemoGameBehavior
    Init()
    Pause(allBinaryGameCanvas IAllBinaryGameCanvas)
    UnPause(allBinaryGameCanvas IAllBinaryGameCanvas)
    UpdateTouch(allBinaryGameCanvas IAllBinaryGameCanvas)
    UpdateScreenButtonPaintable(allBinaryGameCanvas IAllBinaryGameCanvas)
    SetGameState(allBinaryGameCanvas IAllBinaryGameCanvas)
    RemoveAllGameKeyInputListeners(allBinaryGameCanvas IAllBinaryGameCanvas)
    UpdateEndGameProcessor(allBinaryGameCanvas IAllBinaryGameCanvas)
    BuildGame(allBinaryGameCanvas IAllBinaryGameCanvas)
    Run(allBinaryGameCanvas IAllBinaryGameCanvas)
    SetHighScore(abeClientInformation AbeClientInformationInterface, allBinaryGameCanvas IAllBinaryGameCanvas, name string, score int64, autoSubmit bool, isLast bool)
}

func (this *DemoGameBehavior) DemoGameBehavior_() *DemoGameBehavior {
    return this
}

var DemoGameBehavior_Instance IDemoGameBehavior 

func (this *DemoGameBehavior) initFields() {
    this.LogUtil = LogUtil_GetInstance()
}

func NewDemoGameBehavior() *DemoGameBehavior {
javaObject := new(DemoGameBehavior)
 return JavaInit_NewDemoGameBehavior(javaObject, javaObject) }
func JavaInit_NewDemoGameBehavior(this *DemoGameBehavior, javaSelf any) *DemoGameBehavior {
this.javaDesktopSelf = javaSelf

DemoGameBehavior_EnsureInitialized()

    
    this.initFields()
    return this
}


func DemoGameBehavior_GetInstance() IDemoGameBehavior {
DemoGameBehavior_EnsureInitialized()

        return (*DemoGameBehavior_Instance_Access())
}


// throws Exception
func (this *DemoGameBehavior) Init() {
}


func (this *DemoGameBehavior) Pause(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

}


func (this *DemoGameBehavior) UnPause(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

}


// throws Exception
func (this *DemoGameBehavior) UpdateTouch(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

}


// throws Exception
func (this *DemoGameBehavior) UpdateScreenButtonPaintable(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

        allBinaryGameCanvas.SetTouchPaintableP(NullPaintable_GetInstance())
}


// throws Exception
func (this *DemoGameBehavior) SetGameState(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

}


func (this *DemoGameBehavior) RemoveAllGameKeyInputListeners(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

}


// throws Exception
func (this *DemoGameBehavior) UpdateEndGameProcessor(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

}


// throws Exception
func (this *DemoGameBehavior) BuildGame(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

}


// throws Exception
func (this *DemoGameBehavior) Run(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

        var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
        this.LogUtil.PutF(JavaDesktopString(GameTypeFactory_GetInstance().BOT), this, commonStrings.RUN)
}


// throws Exception
func (this *DemoGameBehavior) SetHighScore(abeClientInformation AbeClientInformationInterface, allBinaryGameCanvas IAllBinaryGameCanvas, name string, score int64, autoSubmit bool, isLast bool) {
abeClientInformation = JavaDesktopDynamic(abeClientInformation)

allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

}

var DemoGameBehavior_classInit JavaClassInit
func DemoGameBehavior_EnsureInitialized() {
DemoGameBehavior_classInit.Ensure(func() {
DemoGameBehavior_Instance = NewDemoGameBehavior()
})
}
func DemoGameBehavior_Instance_Access() *IDemoGameBehavior { DemoGameBehavior_EnsureInitialized(); return &DemoGameBehavior_Instance }

func (this *DemoGameBehavior) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *DemoGameBehavior) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
