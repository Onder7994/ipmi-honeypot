FROM vaporio/ipmi-simulator
COPY docker/ipmi_sim_configs/lan.conf /tmp/ipmisim/lan.conf
COPY docker/ipmi_sim_configs/sim.emu /tmp/ipmisim/sim.emu

CMD ["ipmi_sim", "-n", "-c", "/tmp/ipmisim/lan.conf", "-f", "/tmp/ipmisim/sim.emu"]