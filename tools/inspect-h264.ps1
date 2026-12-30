# Offline, local, read-only capability inventory; no screen capture, encoding, sockets, or registry edits.
$ErrorActionPreference='Stop'
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class AirLinkMediaInventory {
    [StructLayout(LayoutKind.Sequential)] struct TypeInfo {public Guid Major, Subtype;}
    [DefaultDllImportSearchPaths(DllImportSearchPath.System32)]
    [DllImport("mfplat.dll")] static extern int MFStartup(uint version,uint flags);
    [DefaultDllImportSearchPaths(DllImportSearchPath.System32)]
    [DllImport("mfplat.dll")] static extern int MFShutdown();
    [DefaultDllImportSearchPaths(DllImportSearchPath.System32)]
    [DllImport("mfplat.dll")] static extern int MFTEnumEx(Guid category,uint flags,IntPtr input,ref TypeInfo output,out IntPtr array,out uint count);
    public static uint Count() {
        Marshal.ThrowExceptionForHR(MFStartup(0x00020070,1));
        try {
            var t=new TypeInfo {Major=new Guid("73646976-0000-0010-8000-00aa00389b71"), Subtype=new Guid("34363248-0000-0010-8000-00aa00389b71")};
            IntPtr a;uint n;var hr=MFTEnumEx(new Guid("f79eac7d-e545-4387-bdee-d647d7bde42a"),0x44,IntPtr.Zero,ref t,out a,out n);
            Marshal.ThrowExceptionForHR(hr);
            try {for(int i=0;i<n;i++){var p=Marshal.ReadIntPtr(a,checked(i*IntPtr.Size));if(p!=IntPtr.Zero)Marshal.Release(p);}return n;}
            finally {if(a!=IntPtr.Zero)Marshal.FreeCoTaskMem(a);}
        } finally {MFShutdown();}
    }
}
'@
try { $n=[AirLinkMediaInventory]::Count(); [pscustomobject]@{hardwareH264TransformsListed=$n;encoderActivated=$false;videoFramesTested=0} | ConvertTo-Json }
catch { Write-Error "Media Foundation enumeration unavailable. This is not evidence for or against 30 FPS. $($_.Exception.GetType().Name)" }
