from pymodbus.server.sync import StartTcpServer
from pymodbus.datastore import ModbusSlaveContext, ModbusServerContext
from pymodbus.datastore.store import ModbusSequentialDataBlock
import os
import random
import threading
import time


def make_slave(v: int) -> ModbusSlaveContext:
    return ModbusSlaveContext(
        di=ModbusSequentialDataBlock(0, [0] * 10),
        co=ModbusSequentialDataBlock(0, [0] * 10),
        hr=ModbusSequentialDataBlock(0, [v] + [0] * 99),
        ir=ModbusSequentialDataBlock(0, [0] * 100),
        zero_mode=True,
    )


initial = [
    int(os.getenv("UPS1", "2305")),
    int(os.getenv("UPS2", "2310")),
    int(os.getenv("UPS3", "2295")),
]

slaves = {1: make_slave(initial[0]), 2: make_slave(initial[1]), 3: make_slave(initial[2])}
context = ModbusServerContext(slaves=slaves, single=False)


def updater_loop(ctx: ModbusServerContext, period_sec: float = 2.0):
    random.seed()
    while True:
        try:
            for unit_id in (1, 2, 3):
                # значение 220.0–240.0 В, хранится ×10 (2200–2400)
                new_val = int(random.uniform(2200, 2400))
                slave = ctx[unit_id]
                slave.setValues(3, 0, [new_val])  # fc=3 (Holding Registers), addr=0
        except Exception:
            # не прерываем цикл обновления при редких гонках
            pass
        time.sleep(period_sec)

if __name__ == "__main__":
    port = int(os.getenv("MODBUS_PORT", "1502"))
    t = threading.Thread(target=updater_loop, args=(context, float(os.getenv("UPDATE_PERIOD", "2"))), daemon=True)
    t.start()
    StartTcpServer(context, address=("0.0.0.0", port))


