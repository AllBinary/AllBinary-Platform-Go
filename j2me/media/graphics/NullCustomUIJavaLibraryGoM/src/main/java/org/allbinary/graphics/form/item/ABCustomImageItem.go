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

type ABCustomImageItem struct {
javaDesktopSelf any

    ABCustomItem
    YOffset int
}

// The Java class ABCustomImageItem has subclasses so its variables are this interface
type IABCustomImageItem interface {
    IABCustomItem
    ABCustomImageItem_() *ABCustomImageItem
    GetImage() IImage
}

func (this *ABCustomImageItem) ABCustomImageItem_() *ABCustomImageItem {
    return this
}


func (this *ABCustomImageItem) initFields() {
    this.YOffset = 0
}


func NewABCustomImageItem(label string, image IImage, layout int, altText string, basicColor *BasicColor, yOffset int) *ABCustomImageItem {
image = JavaDesktopDynamic(image)

javaObject := new(ABCustomImageItem)
 return JavaInit_NewABCustomImageItem(javaObject, javaObject, label, image, layout, altText, basicColor, yOffset) }
func JavaInit_NewABCustomImageItem(this *ABCustomImageItem, javaSelf any, label string, image IImage, layout int, altText string, basicColor *BasicColor, yOffset int) *ABCustomImageItem {
this.javaDesktopSelf = javaSelf

image = JavaDesktopDynamic(image)

    
        JavaInit_NewABCustomItem(&this.ABCustomItem, javaSelf, label, basicColor, basicColor)
        this.initFields()
    return this
}


func (this *ABCustomImageItem) GetImage() IImage {
        return (*NullImage_NULL_IMAGE_Access())
}


func (this *ABCustomImageItem) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *ABCustomImageItem) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
