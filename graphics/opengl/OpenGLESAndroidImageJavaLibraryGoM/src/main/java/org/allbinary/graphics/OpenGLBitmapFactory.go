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

type OpenGLBitmapFactory struct {
    PlatformBitmapBaseFactory
    ARGB_8888 *Config
}

var OpenGLBitmapFactory_Instance *OpenGLBitmapFactory = NewOpenGLBitmapFactory()

func (this *OpenGLBitmapFactory) initFields() {
    this.ARGB_8888 = NewConfig(this, Bitmap_Config.ARGB_8888)
}

func NewOpenGLBitmapFactory() *OpenGLBitmapFactory {
    this := &OpenGLBitmapFactory{}
    this.PlatformBitmapBaseFactory = *NewPlatformBitmapBaseFactory()
    this.initFields()
    return this
}


func OpenGLBitmapFactory_GetInstance() *OpenGLBitmapFactory {
        return OpenGLBitmapFactory_Instance
}


func (this *OpenGLBitmapFactory) CreateBitmap_Java(width int, height int, config *Config) *OpenGLBitmap {
        return NewOpenGLBitmap(Bitmap_CreateBitmap(width, height, config.BitmapConfig))
}


// throws IOException
func (this *OpenGLBitmapFactory) DecodeStream(inputStream IInputStream) *OpenGLBitmap {
        return NewOpenGLBitmap(BitmapFactory_DecodeStream(inputStream))
}


func (this *OpenGLBitmapFactory) CreateBitmap(image IImage) IPlatformBitmapBase {
        return NewOpenGLBitmap((func() AndroidImageInterface { value := any(image); if value == nil { var zero AndroidImageInterface; return zero }; return value.(AndroidImageInterface) }()).GetBitmap())
}

type Config struct {
    Outer *OpenGLBitmapFactory
    BitmapConfig *Config
}


func (this *Config) initFields() {
        
}
    

    func NewConfig(outer *OpenGLBitmapFactory, bitmapConfig *Config) *Config {
        this := &Config{}
        this.Outer = outer
        this.initFields()
            this.BitmapConfig = bitmapConfig
        return this
    }

