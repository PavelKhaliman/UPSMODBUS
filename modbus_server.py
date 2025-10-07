from pymodbus.server.sync import StartTcpServer
from pymodbus.datastore import ModbusSlaveContext, ModbusServerContext
from pymodbus.datastore.store import ModbusSequentialDataBlock
import logging


logging.basicConfig(level=logging.INFO)


def make_slave(v: int) -> ModbusSlaveContext:
    return ModbusSlaveContext(
        di=ModbusSequentialDataBlock(0, [0] * 10),
        co=ModbusSequentialDataBlock(0, [0] * 10),
        hr=ModbusSequentialDataBlock(0, [v] + [0] * 99),  # HR@0 = v (напряжение×10)
        ir=ModbusSequentialDataBlock(0, [0] * 100),
        zero_mode=True,
    )


context = ModbusServerContext(
    slaves={
        1: make_slave(2305),  # 230.5 В
        2: make_slave(2310),  # 231.0 В
        3: make_slave(2295),  # 229.5 В
    },
    single=False,
)


if __name__ == "__main__":
    # TCP сервер на 1502
    StartTcpServer(context, address=("0.0.0.0", 1502))
