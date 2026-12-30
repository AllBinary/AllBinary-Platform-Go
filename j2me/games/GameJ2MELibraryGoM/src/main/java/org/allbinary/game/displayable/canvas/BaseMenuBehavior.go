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

type BaseMenuBehavior struct {
javaDesktopSelf any

}

// The Java class BaseMenuBehavior has subclasses so its variables are this interface
type IBaseMenuBehavior interface {
    BaseMenuBehavior_() *BaseMenuBehavior
    OnDisplayChangeEvent(allBinaryGameCanvas IAllBinaryGameCanvas, displayChangeEvent *DisplayChangeEvent)
    InitSpecialPaint(allBinaryGameCanvas IAllBinaryGameCanvas)
    InitMenu(allBinaryGameCanvas IAllBinaryGameCanvas)
    UpdateMenu(allBinaryGameCanvas IAllBinaryGameCanvas)
    PopupMenu(allBinaryGameCanvas IAllBinaryGameCanvas)
    CloseMenu(allBinaryGameCanvas IAllBinaryGameCanvas)
}

func (this *BaseMenuBehavior) BaseMenuBehavior_() *BaseMenuBehavior {
    return this
}

var BaseMenuBehavior_Instance IBaseMenuBehavior 

func NewBaseMenuBehavior() *BaseMenuBehavior {
javaObject := new(BaseMenuBehavior)
 return JavaInit_NewBaseMenuBehavior(javaObject, javaObject) }
func JavaInit_NewBaseMenuBehavior(this *BaseMenuBehavior, javaSelf any) *BaseMenuBehavior {
this.javaDesktopSelf = javaSelf

BaseMenuBehavior_EnsureInitialized()

    
    return this
}


func BaseMenuBehavior_GetInstance() IBaseMenuBehavior {
BaseMenuBehavior_EnsureInitialized()

        return (*BaseMenuBehavior_Instance_Access())
}


// throws Exception
func (this *BaseMenuBehavior) OnDisplayChangeEvent(allBinaryGameCanvas IAllBinaryGameCanvas, displayChangeEvent *DisplayChangeEvent) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

}


func (this *BaseMenuBehavior) InitSpecialPaint(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

        allBinaryGameCanvas.SetNonBotPaintableP(NullPaintable_GetInstance())
}


// throws Exception
func (this *BaseMenuBehavior) InitMenu(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

}


// throws Exception
func (this *BaseMenuBehavior) UpdateMenu(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

}


// throws Exception
func (this *BaseMenuBehavior) PopupMenu(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

}


func (this *BaseMenuBehavior) CloseMenu(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

}

var BaseMenuBehavior_classInit JavaClassInit
func BaseMenuBehavior_EnsureInitialized() {
BaseMenuBehavior_classInit.Ensure(func() {
BaseMenuBehavior_Instance = NewBaseMenuBehavior()
})
}
func BaseMenuBehavior_Instance_Access() *IBaseMenuBehavior { BaseMenuBehavior_EnsureInitialized(); return &BaseMenuBehavior_Instance }

func (this *BaseMenuBehavior) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *BaseMenuBehavior) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
