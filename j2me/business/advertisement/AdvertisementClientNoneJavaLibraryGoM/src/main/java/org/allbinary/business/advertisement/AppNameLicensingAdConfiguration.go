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

type AppNameLicensingAdConfiguration struct {
    AdConfiguration
}



func NewAppNameLicensingAdConfiguration() *AppNameLicensingAdConfiguration {
javaObject := new(AppNameLicensingAdConfiguration)
 return JavaInit_NewAppNameLicensingAdConfiguration(javaObject, javaObject) }
func JavaInit_NewAppNameLicensingAdConfiguration(this *AppNameLicensingAdConfiguration, javaSelf any) *AppNameLicensingAdConfiguration {
    
        JavaInit_NewAdConfiguration(&this.AdConfiguration, javaSelf, []any{StringUtil_GetInstance().EMPTY_STRING, StringUtil_GetInstance().EMPTY_STRING, StringUtil_GetInstance().EMPTY_STRING})
    return this
}
