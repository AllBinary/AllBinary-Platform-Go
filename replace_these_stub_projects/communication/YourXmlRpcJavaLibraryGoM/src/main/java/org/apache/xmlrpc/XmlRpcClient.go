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

type XmlRpcClient struct {
    Url *URL
}

// Implements XmlRpcHandler

// The Java class XmlRpcClient has subclasses so its variables are this interface
type IXmlRpcClient interface {
    XmlRpcClient_() *XmlRpcClient
    GetURL() *URL
    SetBasicAuthentication(user string, password string)
    Execute(method string, params IBasicArrayList) any
    ExecuteWithCrypt(method string, params IBasicArrayList, cryptInterface CryptInterface) any
}

func (this *XmlRpcClient) XmlRpcClient_() *XmlRpcClient {
    return this
}


func (this *XmlRpcClient) initFields() {
    
}


func NewXmlRpcClient(url string) *XmlRpcClient {
    this := &XmlRpcClient{}
    this.initFields()
        this.Url = NewURL(url)
    return this
}


func (this *XmlRpcClient) GetURL() *URL {
        return this.Url
}


func (this *XmlRpcClient) SetBasicAuthentication(user string, password string) {
}


// throws XmlRpcException, IOException
func (this *XmlRpcClient) Execute(method string, params IBasicArrayList) any {
        return NullUtil_GetInstance().NULL_OBJECT
}


// throws XmlRpcException, IOException
func (this *XmlRpcClient) ExecuteWithCrypt(method string, params IBasicArrayList, cryptInterface CryptInterface) any {
        return NullUtil_GetInstance().NULL_OBJECT
}

