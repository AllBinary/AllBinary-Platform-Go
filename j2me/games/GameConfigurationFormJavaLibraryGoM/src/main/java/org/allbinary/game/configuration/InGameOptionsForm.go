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

type InGameOptionsForm struct {
    CommandForm
}

var InGameOptionsForm_DISPLAY ICommand 
var InGameOptionsForm_SAVE ICommand 
var InGameOptionsForm_DEFAULT ICommand 


func NewInGameOptionsForm(commandListener CommandListener, title string, backgrounBasicColor *BasicColor, foregroundBasicColor *BasicColor) *InGameOptionsForm {
commandListener = JavaDesktopDynamic(commandListener)

javaObject := new(InGameOptionsForm)
 return JavaInit_NewInGameOptionsForm(javaObject, javaObject, commandListener, title, backgrounBasicColor, foregroundBasicColor) }
func JavaInit_NewInGameOptionsForm(this *InGameOptionsForm, javaSelf any, commandListener CommandListener, title string, backgrounBasicColor *BasicColor, foregroundBasicColor *BasicColor) *InGameOptionsForm {
commandListener = JavaDesktopDynamic(commandListener)

InGameOptionsForm_EnsureInitialized()

    
        JavaInit_NewCommandForm(&this.CommandForm, javaSelf, commandListener, title, backgrounBasicColor, foregroundBasicColor)
        this.LogUtil.PutF(this.CommonStrings.START, this, this.CommonStrings.CONSTRUCTOR)
        var gameFeatureFormUtil *GameFeatureFormUtil = GameFeatureFormUtil_GetInstance(); _ = gameFeatureFormUtil
        gameFeatureFormUtil.AddChoiceGroup(this, InGameFeatureChoiceGroups_GetExclusiveInstance().Get(), Choice_EXCLUSIVE)
        gameFeatureFormUtil.AddChoiceGroup(this, InGameFeatureChoiceGroups_GetMultipleInstance().Get(), Choice_MULTIPLE)
        this.InitCommands(commandListener)
    return this
}


func (this *InGameOptionsForm) InitCommands(cmdListener CommandListener) {
cmdListener = JavaDesktopDynamic(cmdListener)

        this.RemoveAllCommands()
        this.AddCommand(GameCommandsFactory_GetInstance().CLOSE_AND_SHOW_GAME_CANVAS)
        this.AddCommand((*InGameOptionsForm_DEFAULT_Access()))
        JavaDesktopDynamic[IDisplayable](this).SetCommandListener(cmdListener)
}

var InGameOptionsForm_classInit JavaClassInit
func InGameOptionsForm_EnsureInitialized() {
InGameOptionsForm_classInit.Ensure(func() {
InGameOptionsForm_DISPLAY = NewCommand("Options In Game", StringUtil_GetInstance().EMPTY_STRING, Command_SCREEN, 1)
InGameOptionsForm_SAVE = NewCommand("Save", StringUtil_GetInstance().EMPTY_STRING, Command_SCREEN, 1)
InGameOptionsForm_DEFAULT = NewCommand("Default", StringUtil_GetInstance().EMPTY_STRING, Command_SCREEN, 1)
})
}
func InGameOptionsForm_DISPLAY_Access() *ICommand { InGameOptionsForm_EnsureInitialized(); return &InGameOptionsForm_DISPLAY }
func InGameOptionsForm_SAVE_Access() *ICommand { InGameOptionsForm_EnsureInitialized(); return &InGameOptionsForm_SAVE }
func InGameOptionsForm_DEFAULT_Access() *ICommand { InGameOptionsForm_EnsureInitialized(); return &InGameOptionsForm_DEFAULT }
