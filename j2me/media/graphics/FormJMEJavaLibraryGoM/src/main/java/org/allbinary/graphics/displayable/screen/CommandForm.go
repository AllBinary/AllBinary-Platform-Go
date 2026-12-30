/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2002 AllBinary 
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

type CommandForm struct {
javaDesktopSelf any

    Form
    LogUtil *LogUtil
    CommonStrings *CommonStrings
    RepaintProcessor IProcessor
    CommandStack *ABStack[any]
}

// Implements MyCommandInterface, MenuListener

// The Java class CommandForm has subclasses so its variables are this interface
type ICommandForm interface {
    IForm
    CommandForm_() *CommandForm
    InitCommands(cmdListener CommandListener)
    Open()
    Close()
    Update()
    GetSourceId() int
    AddCommand(command ICommand)
    RemoveAllCommands()
}

func (this *CommandForm) CommandForm_() *CommandForm {
    return this
}

var CommandForm_NULL_COMMAND_FORM any 

func (this *CommandForm) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.CommonStrings = CommonStrings_GetInstance()
    this.RepaintProcessor = ScreenRepaintProcessorFactory_GetInstance().Create(this)
    
}


func CommandForm_GetNullCommandForm() ICommandForm {
CommandForm_EnsureInitialized()

        if (*CommandForm_NULL_COMMAND_FORM_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*CommandForm_NULL_COMMAND_FORM_Access()) = NewCommandForm((*NullCommandListener_NULL_COMMAND_LISTENER_Access()), StringUtil_GetInstance().EMPTY_STRING, BasicColorFactory_GetInstance().BLACK, BasicColorFactory_GetInstance().WHITE)
        }
        return func() ICommandForm { value := any((*CommandForm_NULL_COMMAND_FORM_Access())); if value == nil { var zero ICommandForm; return zero }; return value.(ICommandForm) }()
}


func NewCommandForm(commandListener CommandListener, formTitle string, backgrounBasicColor *BasicColor, foregroundBasicColor *BasicColor) *CommandForm {
commandListener = JavaDesktopDynamic(commandListener)

javaObject := new(CommandForm)
 return JavaInit_NewCommandForm(javaObject, javaObject, commandListener, formTitle, backgrounBasicColor, foregroundBasicColor) }
func JavaInit_NewCommandForm(this *CommandForm, javaSelf any, commandListener CommandListener, formTitle string, backgrounBasicColor *BasicColor, foregroundBasicColor *BasicColor) *CommandForm {
commandListener = JavaDesktopDynamic(commandListener)

this.javaDesktopSelf = javaSelf

CommandForm_EnsureInitialized()

    
        JavaInit_NewForm(&this.Form, javaSelf, formTitle)
        this.initFields()
        this.CommandStack = StdUtil_GetInstance().CreateStack()
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.CONSTRUCTOR, e)
                }
            }()
            this.RepaintProcessor.Process()
            return
        }(); tryControl1 == 1 {
            return this
        }
    return this
}


func (this *CommandForm) InitCommands(cmdListener CommandListener) {
cmdListener = JavaDesktopDynamic(cmdListener)

}


func (this *CommandForm) Open() {
        this.LogUtil.PutF(this.CommonStrings.START, this, "open")
}


// throws Exception
func (this *CommandForm) Close() {
        this.LogUtil.PutF(this.CommonStrings.START, this, this.CommonStrings.CLOSE)
}


// throws Exception
func (this *CommandForm) Update() {
        this.RepaintProcessor.Process()
}


func (this *CommandForm) GetSourceId() int {
        return 0
}


func (this *CommandForm) AddCommand(command ICommand) {
command = JavaDesktopDynamic(command)

        this.CommandStack.Push(command)
        this.Form.AddCommand(command)
}


func (this *CommandForm) RemoveAllCommands() {
        var size int = this.CommandStack.Size(); _ = size
        for index := int(0); index < size; index++ {
            this.Form.RemoveCommand(func() ICommand { value := any(this.CommandStack.Pop()); if value == nil { var zero ICommand; return zero }; return value.(ICommand) }())
        }
}


var CommandForm_classInit JavaClassInit
func CommandForm_EnsureInitialized() {
CommandForm_classInit.Ensure(func() {
CommandForm_NULL_COMMAND_FORM = NullUtil_GetInstance().NULL_OBJECT
})
}
func CommandForm_NULL_COMMAND_FORM_Access() *any { CommandForm_EnsureInitialized(); return &CommandForm_NULL_COMMAND_FORM }

func (this *CommandForm) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *CommandForm) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
