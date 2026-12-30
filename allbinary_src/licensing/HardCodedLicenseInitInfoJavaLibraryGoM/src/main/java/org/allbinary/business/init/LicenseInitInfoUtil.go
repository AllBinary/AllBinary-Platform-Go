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

type LicenseInitInfoUtil struct {
    LockObject *SynchObject
    INITFILENAME string
    ABOUT string
    PRIVACY_POLICY string
    OFFICIAL_ALLBINARY_SERVICES_SERVER string
}

var LicenseInitInfoUtil_Instance *LicenseInitInfoUtil 

func (this *LicenseInitInfoUtil) initFields() {
    this.LockObject = NewSynchObject()
    this.INITFILENAME = "licenseinitdata.dat"
    this.ABOUT = "about"
    this.PRIVACY_POLICY = "privacy_policy"
    this.OFFICIAL_ALLBINARY_SERVICES_SERVER = "https://services.allbinary.com/LicServ/serverssl.php"
}


func LicenseInitInfoUtil_GetInstance() *LicenseInitInfoUtil {
LicenseInitInfoUtil_EnsureInitialized()

        return (*LicenseInitInfoUtil_Instance_Access())
}


func (this *LicenseInitInfoUtil) SetFilePath(filePath string) {
        { // synchronized (this.LockObject)
        }
}


func NewLicenseInitInfoUtil() *LicenseInitInfoUtil {
javaObject := new(LicenseInitInfoUtil)
 return JavaInit_NewLicenseInitInfoUtil(javaObject, javaObject) }
func JavaInit_NewLicenseInitInfoUtil(this *LicenseInitInfoUtil, javaSelf any) *LicenseInitInfoUtil {
LicenseInitInfoUtil_EnsureInitialized()

    
    this.initFields()
    return this
}


// throws Exception
func (this *LicenseInitInfoUtil) Write(initData *LicenseInitInfo) {
        { // synchronized (this.LockObject)
        }
}


// throws Exception
func (this *LicenseInitInfoUtil) Read() *LicenseInitInfo {
        { // synchronized (this.LockObject)
            return this.ReadAgain(0)
        }
    panic("unreachable")
}


// throws Exception
func (this *LicenseInitInfoUtil) ReadAgain(initializeCounter int) *LicenseInitInfo {
        { // synchronized (this.LockObject)
            var licenseInitInfo *LicenseInitInfo = NewLicenseInitInfo(); _ = licenseInitInfo
            licenseInitInfo.ClearServers()
            licenseInitInfo.AddServer(this.OFFICIAL_ALLBINARY_SERVICES_SERVER)
            return licenseInitInfo
        }
    panic("unreachable")
}

var LicenseInitInfoUtil_classInit JavaClassInit
func LicenseInitInfoUtil_EnsureInitialized() {
LicenseInitInfoUtil_classInit.Ensure(func() {
LicenseInitInfoUtil_Instance = NewLicenseInitInfoUtil()
})
}
func LicenseInitInfoUtil_Instance_Access() **LicenseInitInfoUtil { LicenseInitInfoUtil_EnsureInitialized(); return &LicenseInitInfoUtil_Instance }
