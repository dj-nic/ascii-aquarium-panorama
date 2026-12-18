import json
import queue
import socket
import tempfile
import threading
import unittest
from datetime import datetime
from pathlib import Path
from unittest.mock import patch, Mock

import wall
import online
import schedule


class PanoramaTest(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.directory = Path(directory.name)

    def test_display_repaints_only_on_console_return(self):
        screen, frames = Mock(), Mock()
        screen.getmaxyx.return_value = (45,160)
        frame = b" 0"*7200
        frames.get.side_effect = [(0,frame)]*5 + [queue.Empty()]
        with patch.object(wall,"SCALE",150), patch.object(wall,"curses"), \
             patch.object(wall,"MONO",side_effect=[0,0,5,5,10,10,11,11,12,12]), \
             patch.object(Path,"read_text",side_effect=["tty8"]*3+["tty1","tty8"]), \
             patch.dict(wall.os.environ,WATCHDOG_USEC="30000000",NOTIFY_SOCKET="/test"), \
             patch.object(socket,"socket") as sock, patch.object(wall.time,"sleep"):
            with self.assertRaises(queue.Empty):
                wall.display(screen,frames)
        self.assertEqual(screen.refresh.call_count,5)
        self.assertEqual(screen.clearok.call_count,2)
        self.assertEqual(screen.insch.call_count,2)
        self.assertEqual(sock.return_value.__enter__.return_value.sendto.call_count,3)

    def test_positions(self):
        path = self.directory/"row"
        row = wall.Row(path,0)
        row.join("A",1)
        row.join("B",2)
        row.leave("A",3)
        row.join("C",4)
        self.assertIsNone(row.snapshot(122.99)[0])
        row.join("A",122.99)
        self.assertEqual(row.order,["A","B","C"])
        row.leave("A",124)
        self.assertEqual(len(row.snapshot(244)),2)
        row.join("A",245)
        self.assertEqual(row.order,["B","C","A"])
        reboot = wall.Row(path,300)
        reboot.join("C",301)
        reboot.join("B",302)
        self.assertEqual(reboot.order,row.order)
        self.assertEqual(len(reboot.snapshot(420)),2)

    def test_stream(self):
        row = wall.Row(self.directory/"row",0)
        key = b"demo"
        sender,receiver = socket.socketpair()
        receiver.settimeout(4)
        server = threading.Thread(target=wall.publish,args=(sender,"A",key,row),daemon=True)
        server.start()
        secret = wall.session(receiver,key,False)
        frames = queue.Queue(1)
        def consume():
            try:
                wall.follow(receiver,secret,frames)
            except OSError:
                pass
        wall.daemon(consume)
        for i in range(120):
            frame = bytes([i,93])*(wall.SIZE//2)
            deadline = wall.MONO()+2
            while not row.snapshot(wall.MONO()):
                if wall.MONO()>deadline:
                    self.fail("Anmeldung")
            row.active["A"].put((wall.MONO(),2,90,frame))
            stamp,cmd,remaining,payload = frames.get(timeout=3)
            self.assertEqual(remaining,90)
            self.assertEqual((cmd,payload),(2,frame))
            self.assertLess(abs(stamp-wall.MONO()),0.2)
        receiver.shutdown(socket.SHUT_RDWR)
        receiver.close()
        server.join(5)
        self.assertFalse(server.is_alive())

    def test_temperature(self):
        from settings import Thermal
        t=Thermal()
        for temp,sec,fps in [(69,0,20),(70,1,16),(75,2,12),(80,3,8),(78,4,8),(77,5,8),(77,34,8),(77,35,12),(71,36,12),(71,66,16),(67,67,16),(67,97,20)]:
            self.assertEqual(t.fps(temp,sec),fps)
    def test_dwd(self):
        now=datetime(2026,12,15,12,tzinfo=schedule.ZONE)
        stamp=int(now.timestamp()*1000)
        alert=dict(start=stamp-100,end=stamp+90000,level=3,event="GEWITTER")
        data=dict(time=stamp,warnings={"103458000":[dict(alert,level=4)],"103403000":[alert,dict(alert,level=2)]})
        path=self.directory/"dwd"
        with patch.object(schedule,"WARNINGS",path):
            path.write_text(json.dumps(online.parse_dwd("warnWetter.loadWarnings("+json.dumps(data)+");")))
            self.assertEqual(schedule.warning(now)["Level"],3)
            self.assertFalse(schedule.warning(now.replace(minute=2)))
            self.assertFalse(schedule.warning(now.replace(hour=13,minute=1)))
            with self.assertRaises(ValueError):
                online.parse_dwd("<html>Portal</html>")

    def test_metrics(self):
        import btupdate
        with tempfile.TemporaryDirectory() as folder:
            stats=Path(folder)/"aqua-stats"
            stats.write_text(json.dumps(dict(connected=True,temperature=61,fps=19.5,rtt=13,late=2)))
            a,b=socket.socketpair()
            self.addCleanup(a.close)
            self.addCleanup(b.close)
            def server():
                btupdate.receive(btupdate.Stream(a,b"test",True))
            with patch.object(btupdate,"Path",return_value=stats):
                wall.daemon(server)
                client=btupdate.Stream(b,b"test",False)
                self.assertEqual(client.recv().decode(),btupdate.VERSION)
                client.send(b"metrics")
                line=btupdate.format_metrics(json.loads(client.recv()))
                for field in ("61 C","19.5 FPS","13 ms","2 %"):
                    self.assertIn(field,line)

    def test_route_and_ground_transitions(self):
        def sample(alt):
            return dict(ac=[dict(flight="EWG123 ",hex="abc123",dst=1,seen_pos=0,alt_baro=alt)])
        with patch.object(online,"previous",{}),patch.object(online,"routes",{}),patch.object(online,"route_retry",0),patch.object(online,"lookup_route",return_value="FRA>DUS") as request:
            online.enrich(sample("ground"),1000)
            up=sample(1700)
            online.enrich(up,1060)
            self.assertEqual(up["ac"][0]["observed"],"START")
            self.assertEqual(up["ac"][0]["route"],"FRA>DUS")
            down=sample("ground")
            online.enrich(down,1120)
            self.assertEqual(down["ac"][0]["observed"],"LANDUNG")
            request.assert_called_once_with("EWG123")
            later=sample(1800)
            online.enrich(later,3100)
            self.assertNotIn("observed",later["ac"][0])
        with patch.object(online,"previous",{}),patch.object(online,"routes",{}),patch.object(online,"route_retry",0),patch.object(online,"lookup_route",side_effect=OSError("proxy blocked")):
            data=sample(1500)
            online.enrich(data,1000)
            self.assertNotIn("route",data["ac"][0])

    def test_calendar(self):
        (self.directory/"bundesland").write_text("NI")
        (self.directory/"ruhetage.txt").write_text("2026-12-17")
        with patch.object(schedule,"CONFIG",self.directory):
            plan=schedule.Schedule()
        for when,action in [
            ("12-15 07:29",1),("12-15 07:30",2),("12-15 12:00",3),
            ("12-15 12:01",2),("12-15 16:00",1),("12-17 10:00",1),
            ("12-19 10:00",1),("12-25 10:00",1),("10-31 10:00",1),
            ("06-04 10:00",2)]:
            now=datetime.fromisoformat("2026-"+when)
            self.assertEqual(plan.action(now),action,when)
        with patch.object(schedule,"SYNC",self.directory/"missing"), patch.object(schedule,"ready",return_value=False):
            self.assertEqual(plan.get(),({},0))
        for day,expected in [(15,15),(17,0),(19,0),(25,0)]:
            now=datetime(2026,12,day,15,59,45,tzinfo=schedule.ZONE)
            self.assertEqual(plan.until_close({"Now":int(now.timestamp())},plan.action(now)),expected)
        for minute,expected in [(30,True),(34,True),(35,False)]:
            now=datetime(2026,12,15,7,minute,59,tzinfo=schedule.ZONE)
            self.assertEqual(plan.panels(now,plan.action(now))["Morning"],expected)
        for day,next_day,greeting in [(18,21,"Wochenende"),(24,28,"Weihnachten"),(16,18,"Feierabend")]:
            now=datetime(2026,12,day,15,58,tzinfo=schedule.ZONE)
            panels=plan.panels(now,plan.action(now))
            self.assertIn(greeting,panels["Farewell"])
            self.assertIn(str(next_day)+".12.2026 um 07:30",panels["NextOpen"])
        slots=[online.due(datetime(2026,12,15,h,m),True) for h in range(24) for m in range(60)]
        self.assertEqual(sum(a for a,b in slots),9)
        self.assertEqual(sum(b for a,b in slots),8)
        self.assertEqual(sum(a or b for a,b in slots),13)

    def test_backoff(self):
        with patch.object(online,"flight_retry",0), patch.object(online,"failures",0), patch.object(online,"fetch",side_effect=OSError("proxy blocked")) as fetch:
            online.refresh_flights()
            online.refresh_flights()
            self.assertEqual(fetch.call_count,1)
            self.assertGreater(online.flight_retry,wall.MONO()+110)

    def test_static_frame(self):
        screen=Mock()
        screen.getmaxyx.return_value=(45,160)
        q=Mock()
        frame=bytes(wall.SIZE)
        q.get.side_effect=[(0,frame),(0,frame),(0,frame),StopIteration()]
        with patch.object(Path,"read_text",return_value="tty8"), patch.object(wall,"MONO",side_effect=[1,1,2,2,7,7]), patch.object(wall.curses,"curs_set"), patch.object(wall.curses,"init_pair"):
            with self.assertRaises(StopIteration):
                wall.display(screen,q)
        self.assertEqual(screen.clearok.call_count,1)
        self.assertEqual(screen.insch.call_count,1)

    def test_seams(self):
        whole = bytes(i%251 for i in range(3*wall.SIZE))
        pieces=[wall.tile(whole,3,i) for i in range(3)]
        self.assertEqual(b"".join(tile[j:j+320] for j in range(0,wall.SIZE,320) for tile in pieces),whole)


if __name__=="__main__":
    unittest.main()
