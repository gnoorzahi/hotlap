package main

/*
#cgo LDFLAGS: -framework IOKit -framework CoreFoundation
#include <IOKit/IOKitLib.h>
#include <string.h>
#include <stdlib.h>

// Both kIOMainPortDefault and kIOMasterPortDefault resolve to MACH_PORT_NULL (0).
// Use it directly to avoid deprecation warnings across SDK versions.
#define SMC_PORT MACH_PORT_NULL

#define SMC_CMD_READ_KEYINFO 9
#define SMC_CMD_READ_BYTES   5
#define KERNEL_INDEX_SMC     2

typedef struct {
    char   major;
    char   minor;
    char   build;
    char   reserved[1];
    UInt16 release;
} SMCKeyData_vers_t;

typedef struct {
    UInt16 version;
    UInt16 length;
    UInt32 cpuPLimit;
    UInt32 gpuPLimit;
    UInt32 memPLimit;
} SMCKeyData_pLimitData_t;

typedef struct {
    UInt32 dataSize;
    UInt32 dataType;
    char   dataAttributes;
} SMCKeyData_keyInfo_t;

typedef char SMCBytes_t[32];

typedef struct {
    UInt32                  key;
    SMCKeyData_vers_t       vers;
    SMCKeyData_pLimitData_t pLimitData;
    SMCKeyData_keyInfo_t    keyInfo;
    char                    result;
    char                    status;
    char                    data8;
    UInt32                  data32;
    SMCBytes_t              bytes;
} SMCKeyData_t;

typedef struct {
    UInt32     key;
    UInt32     dataSize;
    UInt32     dataType;
    SMCBytes_t bytes;
} SMCVal_t;

static io_connect_t smcConn;

static UInt32 fourCC(const char *s) {
    return ((UInt32)(unsigned char)s[0] << 24) |
           ((UInt32)(unsigned char)s[1] << 16) |
           ((UInt32)(unsigned char)s[2] << 8)  |
            (UInt32)(unsigned char)s[3];
}

int smcOpen(void) {
    io_iterator_t iter;
    io_object_t   dev;
    kern_return_t kr;

    kr = IOServiceGetMatchingServices(SMC_PORT,
            IOServiceMatching("AppleSMC"), &iter);
    if (kr != kIOReturnSuccess) return -1;

    dev = IOIteratorNext(iter);
    IOObjectRelease(iter);
    if (!dev) return -2;

    kr = IOServiceOpen(dev, mach_task_self(), 0, &smcConn);
    IOObjectRelease(dev);
    return (kr == kIOReturnSuccess) ? 0 : -3;
}

void smcClose(void) {
    IOServiceClose(smcConn);
}

static kern_return_t smcReadKey(const char *keyStr, SMCVal_t *val) {
    SMCKeyData_t in  = {0};
    SMCKeyData_t out = {0};
    size_t       sz  = sizeof(SMCKeyData_t);
    kern_return_t kr;

    memset(val, 0, sizeof(SMCVal_t));
    UInt32 key = fourCC(keyStr);

    // Step 1: get key info (data type + size)
    in.key   = key;
    in.data8 = SMC_CMD_READ_KEYINFO;
    kr = IOConnectCallStructMethod(smcConn, KERNEL_INDEX_SMC, &in, sz, &out, &sz);
    if (kr != kIOReturnSuccess) return kr;

    val->key      = key;
    val->dataSize = out.keyInfo.dataSize;
    val->dataType = out.keyInfo.dataType;

    // Step 2: read key value
    in.keyInfo.dataSize = val->dataSize;
    in.data8 = SMC_CMD_READ_BYTES;
    sz = sizeof(SMCKeyData_t);
    kr = IOConnectCallStructMethod(smcConn, KERNEL_INDEX_SMC, &in, sz, &out, &sz);
    if (kr != kIOReturnSuccess) return kr;

    memcpy(val->bytes, out.bytes, sizeof(val->bytes));
    return kIOReturnSuccess;
}

static double parseTemp(SMCVal_t *val) {
    UInt32 sp78 = fourCC("sp78");
    UInt32 flt  = fourCC("flt ");

    if (val->dataType == sp78 && val->dataSize == 2) {
        int16_t raw = ((int16_t)(unsigned char)val->bytes[0] << 8) |
                       (unsigned char)val->bytes[1];
        return raw / 256.0;
    }
    if (val->dataType == flt && val->dataSize == 4) {
        float f;
        memcpy(&f, val->bytes, 4);
        return (double)f;
    }
    return -1.0;
}

double getCPUTemperature(void) {
    // Try common CPU temperature keys across Intel and Apple Silicon.
    const char *keys[] = {
        "TC0P", "TC0D", "TC0E", "TC0F",          // Intel
        "Tp09", "Tp0T", "Tp01", "Tp05", "Tp0D",  // Apple Silicon
        "Tp0H", "Tp0L", "Tp0P", "Tp0X", "Tp0b",  // Apple Silicon (more cores)
    };
    int n = sizeof(keys) / sizeof(keys[0]);
    double maxTemp = -1.0;

    for (int i = 0; i < n; i++) {
        SMCVal_t val;
        if (smcReadKey(keys[i], &val) != kIOReturnSuccess) continue;
        double t = parseTemp(&val);
        if (t > 0 && t < 150 && t > maxTemp) {
            maxTemp = t;
        }
    }
    return maxTemp;
}

double getGPUTemperature(void) {
    const char *keys[] = {"Tg0f", "Tg0j", "TGDD"};
    int n = sizeof(keys) / sizeof(keys[0]);
    double maxTemp = -1.0;

    for (int i = 0; i < n; i++) {
        SMCVal_t val;
        if (smcReadKey(keys[i], &val) != kIOReturnSuccess) continue;
        double t = parseTemp(&val);
        if (t > 0 && t < 150 && t > maxTemp) {
            maxTemp = t;
        }
    }
    return maxTemp;
}
*/
import "C"

import "fmt"

func openSMC() error {
	if ret := C.smcOpen(); ret != 0 {
		return fmt.Errorf("failed to open SMC connection (code %d)", ret)
	}
	return nil
}

func closeSMC() {
	C.smcClose()
}

func readCPUTemp() (float64, error) {
	temp := float64(C.getCPUTemperature())
	if temp < 0 {
		return 0, fmt.Errorf("could not read CPU temperature from SMC")
	}
	return temp, nil
}

func readGPUTemp() (float64, error) {
	temp := float64(C.getGPUTemperature())
	if temp < 0 {
		return 0, fmt.Errorf("could not read GPU temperature from SMC")
	}
	return temp, nil
}
