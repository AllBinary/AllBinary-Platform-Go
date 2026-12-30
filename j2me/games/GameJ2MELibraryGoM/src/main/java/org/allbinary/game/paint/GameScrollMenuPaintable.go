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

type GameScrollMenuPaintable struct {
javaDesktopSelf any

    BasicGameDemoPaintable
}

// Implements ColorChangeListener

// The Java class GameScrollMenuPaintable has subclasses so its variables are this interface
type IGameScrollMenuPaintable interface {
    IBasicGameDemoPaintable
    GameScrollMenuPaintable_() *GameScrollMenuPaintable
    SetState(state int)
    OnEvent(eventObject IAllBinaryEventObject)
    SetColor(basicColor *BasicColor)
}

func (this *GameScrollMenuPaintable) GameScrollMenuPaintable_() *GameScrollMenuPaintable {
    return this
}



func NewGameScrollMenuPaintable(mainDemoStatePaintable IPaintable, ownershipPaintable IPaintable, helpPaintableInterface IPaintable, basicColor *BasicColor) *GameScrollMenuPaintable {
mainDemoStatePaintable = JavaDesktopDynamic(mainDemoStatePaintable)

ownershipPaintable = JavaDesktopDynamic(ownershipPaintable)

helpPaintableInterface = JavaDesktopDynamic(helpPaintableInterface)

javaObject := new(GameScrollMenuPaintable)
 return JavaInit_NewGameScrollMenuPaintable(javaObject, javaObject, mainDemoStatePaintable, ownershipPaintable, helpPaintableInterface, basicColor) }
func JavaInit_NewGameScrollMenuPaintable(this *GameScrollMenuPaintable, javaSelf any, mainDemoStatePaintable IPaintable, ownershipPaintable IPaintable, helpPaintableInterface IPaintable, basicColor *BasicColor) *GameScrollMenuPaintable {
this.javaDesktopSelf = javaSelf

mainDemoStatePaintable = JavaDesktopDynamic(mainDemoStatePaintable)

ownershipPaintable = JavaDesktopDynamic(ownershipPaintable)

helpPaintableInterface = JavaDesktopDynamic(helpPaintableInterface)

    
        JavaInit_NewBasicGameDemoPaintable(&this.BasicGameDemoPaintable, javaSelf, mainDemoStatePaintable, ownershipPaintable, helpPaintableInterface)
        this.SetColor(basicColor)
        ColorChangeEventHandler_GetInstance().AddListenerInterface(this)
    return this
}


func (this *GameScrollMenuPaintable) SetState(state int) {
        this.SetCurrentStatePaintable(this.GetMainDemoStatePaintable())
}


func (this *GameScrollMenuPaintable) OnEvent(eventObject IAllBinaryEventObject) {
eventObject = JavaDesktopDynamic(eventObject)

}


func (this *GameScrollMenuPaintable) SetColor(basicColor *BasicColor) {
        var mainGameDemoStatePaintable *MainGameDemoStatePaintable = func() *MainGameDemoStatePaintable { value := any(this.GetMainDemoStatePaintable()); if value == nil { var zero *MainGameDemoStatePaintable; return zero }; return value.(*MainGameDemoStatePaintable) }(); _ = mainGameDemoStatePaintable
        var formPaintable *FormPaintable = func() *FormPaintable { value := any(mainGameDemoStatePaintable.GetMenuPaintableInterface()); if value == nil { var zero *FormPaintable; return zero }; return value.(*FormPaintable) }(); _ = formPaintable
        var scrollSelectionForm IScrollSelectionForm = func() IScrollSelectionForm { value := any(formPaintable.GetForm()); if value == nil { var zero IScrollSelectionForm; return zero }; return value.(IScrollSelectionForm) }(); _ = scrollSelectionForm
        mainGameDemoStatePaintable.GetOwnershipPaintableInterface().SetBasicColorP(basicColor)
        scrollSelectionForm.SetButtonBasicColor(basicColor)
        var item IABTextItem; _ = item
        var stringComponent *ABStringComponent; _ = stringComponent
        for index := int(scrollSelectionForm.Size() - 1); index >= 0; index-- {
            item = func() IABTextItem { value := any(scrollSelectionForm.Get(index)); if value == nil { var zero IABTextItem; return zero }; return value.(IABTextItem) }()
            stringComponent = item.GetLabelStringComponent()
            if stringComponent != nil {
                stringComponent.SetForegroundBasicColor(basicColor)
            }
        }
}

func (this *GameScrollMenuPaintable) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *GameScrollMenuPaintable) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
