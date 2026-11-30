"""Pin upstream source and exercise native Stop after its stdin pipe closes.

Use `tests` before the baseline (which must fail exactly two process tests),
then `fix` before compiling the candidate. No host or running process is patched.
"""
from pathlib import Path
import subprocess
import sys

root=Path(sys.argv[1]).resolve()
mode=sys.argv[2]
assert mode in ('tests','fix')
assert subprocess.check_output(['git','-C',str(root),'rev-parse','HEAD'],text=True).strip()=='83d0d0e7f76e23e2e085c8ff67d28b772d35967d'
job=root/'MediaBrowser.Controller/MediaEncoding/TranscodingJob.cs'
test=root/'tests/Jellyfin.Controller.Tests/MediaEncoding/TranscodingJobTests.cs'
expected='12600af384134506a62a057e7682c35287228e30'
assert subprocess.check_output(['git','-C',str(root),'hash-object',str(job)],text=True).strip()==expected
if mode=='tests':
    assert subprocess.check_output(['git','-C',str(root),'hash-object',str(test)],text=True).strip()=='9dc279a5b2beda803a7fa944777283b3a54068de'
    text=test.read_text().replace('using System;\n','using System;\nusing System.Diagnostics;\n',1)
    needle='    private static TranscodingJob CreateJob()'
    assert text.count(needle)==1
    addition='    [Fact]\n    public void Stop_ExitedProcessBeforeNotification_DoesNotThrow()\n        => ExerciseStopProcess("exit 0", alreadyExited: true);\n\n    [Fact]\n    public void Stop_ClosedStandardInputStillRunning_TerminatesOwnedProcess()\n        => ExerciseStopProcess("exec 0<&-; echo ready >&2; exec sleep 60", alreadyExited: false);\n\n    [Fact]\n    public void Stop_NormalQCommand_ExitsNormally()\n        => ExerciseStopProcess("echo ready >&2; read command; test \\"$command\\" = q", alreadyExited: false);\n\n    private static void ExerciseStopProcess(string script, bool alreadyExited)\n    {\n        // These bounded Linux process fixtures run only on the disposable Linux\n        // runner used to build the Ubuntu server candidate.\n        Assert.True(OperatingSystem.IsLinux());\n        using var process = Process.Start(new ProcessStartInfo("/bin/sh")\n        {\n            ArgumentList = { "-c", script },\n            RedirectStandardInput = true,\n            RedirectStandardError = true,\n            UseShellExecute = false,\n        })!;\n        using var job = CreateJob();\n        job.Process = process;\n        // A real process may exit before TranscodeManager observes its exit.\n        job.HasExited = false;\n        try\n        {\n            if (alreadyExited)\n            {\n                Assert.True(process.WaitForExit(5000));\n            }\n            else\n            {\n                Assert.Equal("ready", process.StandardError.ReadLineAsync().WaitAsync(TimeSpan.FromSeconds(5)).GetAwaiter().GetResult());\n            }\n\n            job.Stop();\n            Assert.True(process.WaitForExit(5000));\n        }\n        finally\n        {\n            if (!process.HasExited)\n            {\n                process.Kill();\n                process.WaitForExit(5000);\n            }\n        }\n    }\n\n'
    test.write_text(text.replace(needle,addition+needle,1))
    print('JELLYFIN_NATIVE_STOP_CLOSED_PIPE_TESTS_READY=PASS')
else:
    text=job.read_text().replace('using System.Diagnostics;\n','using System.Diagnostics;\nusing System.IO;\n',1)
    needle='                    process!.StandardInput.WriteLine("q");'
    assert text.count(needle)==1
    replacement='                    try\n                    {\n                        process!.StandardInput.WriteLine("q");\n                    }\n                    catch (IOException)\n                    {\n                        _logger.LogInformation("VIVOAPK_NATIVE_STOP_CLOSED_PIPE_HANDLED=PASS");\n                        // The private live input may end before the native\n                        // exit notification updates HasExited. A closed stdin\n                        // also needs a bounded kill if this owned job still runs.\n                        if (!process!.HasExited)\n                        {\n                            process.Kill();\n                        }\n                    }'
    job.write_text(text.replace(needle,replacement,1))
    print('JELLYFIN_NATIVE_STOP_CLOSED_PIPE_SOURCE_FIX=PASS')
