"""Sequential paired measurements with the same test harness, reversed trial order. No authorized OS input."""
import argparse,os,subprocess,tempfile,pathlib
p=argparse.ArgumentParser();p.add_argument("baseline",type=pathlib.Path);p.add_argument("candidate",type=pathlib.Path);p.add_argument("output",type=pathlib.Path);p.add_argument("--rounds",type=int,default=6);args=p.parse_args()
env=dict(os.environ,GOMAXPROCS='2',GOFLAGS='-buildvcs=false',AIRLINK_MEASURE='1',AIRLINK_CONTROL_LOAD='1');output=args.output.resolve();output.mkdir(exist_ok=True)
with tempfile.TemporaryDirectory() as tmp:
    exes=[]
    for label,tree in [('v080',args.baseline),('v081',args.candidate)]:
        exe=pathlib.Path(tmp)/(label+('.exe' if os.name=='nt' else ''))
        subprocess.run(['go','test','-c','-ldflags=-X main.benchMode=verified','-o',str(exe),'.'],cwd=tree,env=env,check=True);exes.append((label,tree,exe))
    for i in range(args.rounds):
        for label,tree,exe in (exes if i%2==0 else exes[::-1]):
            r=subprocess.run([str(exe),'-test.run=^TestMeasuredTLSFilePath$','-test.v'],cwd=tree,env=env,check=True,capture_output=True,text=True)
            if 'upload_MiBps=' not in r.stdout:raise SystemExit('Harness missing from '+label)
            (output/(label+'-round'+str(i+1)+'.txt')).write_text(r.stdout)
    for label,tree,exe in exes:
        r=subprocess.run([str(exe),'-test.run=^$','-test.bench=^BenchmarkUpload8MiB$','-test.benchtime=5x','-test.count=3','-test.benchmem'],cwd=tree,env=env,check=True,capture_output=True,text=True)
        (output/(label+'-handler.txt')).write_text(r.stdout)
