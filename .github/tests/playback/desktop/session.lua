-- Run inside Jellyfin Media Player's own libmpv, on a fresh hosted runner.
-- Local synthetic media only. No UI, login, OSC or account input.
local root = os.getenv("VIVO_FIXTURE_DIR")
local out = assert(io.open(root.."/result.txt","w"))
local function report(line)
    out:write(line.."\n")
    out:flush()
end
local index, phase, limit, timer, tick, entry = 0, "init", 0, nil, 0, 0
local names={"movie","episode","live"}
local sources={root.."/movie.mkv",root.."/episode.mp4","http://127.0.0.1:28980/channel.m3u8"}
local function prop(k) return mp.get_property(k,"-") end
local function number(k) return mp.get_property_number(k,-1) end
local snapshots,changes,prev=0,0,nil
local hz,db,good=0,-200,0
local function measure()
    local data=mp.get_property_native("af-metadata/refaudio") or {}
    db=tonumber(data["lavfi.astats.1.RMS_level"]) or -200
    local rate=tonumber(data["lavfi.astats.1.Zero_crossings_rate"]) or 0
    hz=math.floor(0.5+rate*number("audio-params/samplerate")/2)
    local expected=(phase=="second" or phase=="off") and 880 or 440
    if db > -48 and math.abs(hz-expected)<75 then
        good=good+1
    else
        good=0
    end
end
local function status()
    return names[index].." "..phase.." time="..prop("time-pos").." video="..prop("video-params/w")..
       " checked="..tostring(changes).." Hz="..prop("audio-params/samplerate")..
       " aid="..prop("aid").." sid="..prop("sid").." cue="..prop("sub-text")..
       " pause="..prop("pause").." signal="..hz.." dB="..string.format("%.1f",db)
end
local function change(which)
    phase=which
    good=0
    limit=mp.get_time()+22
    tick=mp.get_time()
    entry=number("time-pos")
end
local function start()
    index=index+1
    if index==4 then
        timer:kill()
        report("JELLYFIN_NATIVE_PASS")
        return
    end
    snapshots,changes,prev=0,0,nil
    change("start")
    report("OPEN "..names[index])
    mp.commandv("loadfile",sources[index],"replace")
    mp.set_property("pause","no")
end
local function select(a,s)
    mp.set_property("aid",a)
    mp.set_property("sid",s)
    mp.set_property("sub-visibility","yes")
end
mp.register_event("file-loaded",function()
    -- The regular shell normally selects audio and subtitles from PlaybackInfo.
    -- The isolated local file has no shell request, so choose the first tracks.
    if index>=1 and index<=3 then
        select("1",index==3 and "no" or "1")
        mp.commandv("af","set","@refaudio:lavfi=[astats=metadata=1:reset=1]")
        mp.set_property("pause","no")
    end
end)
local function stop()
    report("VIDEO_DECODED samples="..snapshots.." changed="..changes)
    report("STOP "..status())
    mp.commandv("stop")
    change("stopped")
end
local function step()
    if mp.get_time()>limit then
        timer:kill()
        report("FAIL timeout "..status().." ao="..prop("current-ao").." vo="..prop("current-vo"))
        return
    end
    if phase=="stopped" then
        if mp.get_time()-tick>0.6 and prop("idle-active")=="yes" then start() end
        return
    end
    local pos=number("time-pos")
    local cue=prop("sub-text")
    local clip=names[index]
    local video=number("video-params/w")==320 and number("video-params/h")==180
    local audio=number("audio-params/samplerate")==48000 and number("audio-out-params/samplerate")>0
    if video and pos>0 and prop("pause")=="no" then
        local image=mp.command_native({"screenshot-raw","video"})
        if image and image.w==320 and image.h==180 and image.data then
            snapshots=snapshots+1
            if prev and prev~=image.data then changes=changes+1 end
            prev=image.data
        end
    end
    measure()
    local ready=audio and good>=3 and video and changes>=2 and prop("paused-for-cache")~="yes"
    if phase=="start" and ready and pos>=0.5 then
        report("DECODE "..status())
        if index==3 then change("channel")
        else select("1","1"); change("first") end
    elseif phase=="channel" and ready and pos-entry>=7 then
        stop()
    elseif phase=="first" and ready and pos-entry>=1.2 and prop("aid")=="1" and cue:find(clip.."-A-",1,true) then
        report("FIRST "..status())
        select("2","2")
        mp.commandv("seek","18","absolute+exact")
        change("second")
    elseif phase=="second" and ready and pos>=19 and prop("aid")=="2" and cue:find(clip.."-B-",1,true) then
        report("SECOND "..status())
        select("2","no")
        change("off")
    elseif phase=="off" and ready and pos-entry>0.7 and prop("sid")=="no" and (cue=="" or cue=="-") then
        report("OFF "..status())
        mp.set_property("pause","yes")
        change("pause")
    elseif phase=="pause" and prop("pause")=="yes" and mp.get_time()-tick>=0.7 then
        if math.abs(entry-pos)>0.25 then report("FAIL pause drift");timer:kill();return end
        report("PAUSE "..status())
        select("1","1")
        mp.commandv("seek","4","absolute+exact")
        mp.set_property("pause","no")
        change("resume")
    elseif phase=="resume" and ready and pos>5.5 and pos<16 and prop("aid")=="1" and cue:find(clip.."-A-",1,true) then
        stop()
    end
end
report("ENGINE "..prop("mpv-version"))
mp.add_timeout(5,function()
    timer=mp.add_periodic_timer(0.1,step)
    start()
end)
