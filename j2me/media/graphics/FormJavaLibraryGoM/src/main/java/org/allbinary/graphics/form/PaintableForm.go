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

type PaintableForm struct {
javaDesktopSelf any

    ABCustomForm
    CanvasStrings *CanvasStrings
    Rectangle *Rectangle
    X int
    Y int
    FormType *FormType
}

// The Java class PaintableForm has subclasses so its variables are this interface
type IPaintableForm interface {
    IABCustomForm
    PaintableForm_() *PaintableForm
    Init(rectangle *Rectangle, formType *FormType)
    GetWidth() int
}

func (this *PaintableForm) PaintableForm_() *PaintableForm {
    return this
}

var PaintableForm_NULL_PAINTABLE_FORM any 

func (this *PaintableForm) initFields() {
    this.CanvasStrings = CanvasStrings_GetInstance()
    this.Rectangle = (*RectangleFactory_SINGLETON_Access())
    
    
    this.FormType = FormTypeFactory_GetInstance().NULL_FORM_TYPE
}


func PaintableForm_GetNullPaintableForm() IPaintableForm {
PaintableForm_EnsureInitialized()

        if (*PaintableForm_NULL_PAINTABLE_FORM_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*PaintableForm_NULL_PAINTABLE_FORM_Access()) = NewPaintableForm(StringUtil_GetInstance().EMPTY_STRING, make([]IABCustomItem, 0), BasicColorFactory_GetInstance().BLACK, BasicColorFactory_GetInstance().WHITE)
        }
        return func() IPaintableForm { value := any((*PaintableForm_NULL_PAINTABLE_FORM_Access())); if value == nil { var zero IPaintableForm; return zero }; return value.(IPaintableForm) }()
}


func NewPaintableForm(title string, items []IABCustomItem, backgroundBasicColor *BasicColor, foregroundBasicColor *BasicColor) *PaintableForm {
javaObject := new(PaintableForm)
 return JavaInit_NewPaintableForm(javaObject, javaObject, title, items, backgroundBasicColor, foregroundBasicColor) }
func JavaInit_NewPaintableForm(this *PaintableForm, javaSelf any, title string, items []IABCustomItem, backgroundBasicColor *BasicColor, foregroundBasicColor *BasicColor) *PaintableForm {
this.javaDesktopSelf = javaSelf

PaintableForm_EnsureInitialized()

    
        JavaInit_NewABCustomForm(&this.ABCustomForm, javaSelf, title, items, backgroundBasicColor, foregroundBasicColor)
        this.initFields()
        this.SetSelectedIndex(0)
    return this
}


// throws Exception
func (this *PaintableForm) Init(rectangle *Rectangle, formType *FormType) {
        this.Rectangle = rectangle
        var point IGPoint = this.Rectangle.GetPoint(); _ = point
        this.X = point.GetX()
        this.Y = point.GetY()
        this.FormType = formType
}


func (this *PaintableForm) GetWidth() int {
        return this.Rectangle.GetWidth()
}


var PaintableForm_classInit JavaClassInit
func PaintableForm_EnsureInitialized() {
PaintableForm_classInit.Ensure(func() {
PaintableForm_NULL_PAINTABLE_FORM = NullUtil_GetInstance().NULL_OBJECT
})
}
func PaintableForm_NULL_PAINTABLE_FORM_Access() *any { PaintableForm_EnsureInitialized(); return &PaintableForm_NULL_PAINTABLE_FORM }

func (this *PaintableForm) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *PaintableForm) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
