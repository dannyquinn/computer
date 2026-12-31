#include <Arduino.h>

#define CLOCK 2
#define READ_WRITE 3
#define CPU_SYNC 4
#define CLK_STEP 5
#define BAUD_RATE 115200

const unsigned int DATA[] = {37,35,33,31,29,27,25,23};
const unsigned int ADDR[] = {53,51,49,47,45,43,41,39,46,48,50,52,44,42,40,38};

int pulsesRemaining = 0;
bool clkState = LOW;
unsigned long lastToggleTime = 0;
const unsigned int PULSE_INTERVAL = 1; 

void onClock() {
  uint16_t addr = 0;
  uint8_t data = 0;

  for (int i=0; i<16; i++) {
    addr = (addr << 1) | (digitalRead(ADDR[i])?1:0);
  }

  for (int i=0; i<8; i++) {
    data = (data << 1) | (digitalRead(DATA[i])?1:0);
  }

  uint8_t packet[5];
  packet[0] = (addr >> 9) & 0x7f;
  packet[1] = (addr >> 2) & 0x7f;
  packet[2] = ((addr & 0x03) <<5) | (data >> 3);
  packet[3] = (data & 0x07) << 4;

  uint8_t flags = 0x80;
  if (digitalRead(READ_WRITE)) flags |= 0x02;
  if (digitalRead(CPU_SYNC)) flags |= 0x01;
  packet[4] = flags;

  Serial.write(packet, 5);
}

void setup() {
  Serial.begin(BAUD_RATE);
  
  for (int i=0; i<16; i++) {
    pinMode(ADDR[i], INPUT);
  }

  for (int i=0; i<8; i++) {
    pinMode(DATA[i], INPUT);
  }

  pinMode(CLOCK, INPUT);
  pinMode(READ_WRITE, INPUT);
  pinMode(CPU_SYNC, INPUT);

  pinMode(CLK_STEP, OUTPUT);
  digitalWrite(CLK_STEP, LOW);

  attachInterrupt(digitalPinToInterrupt(CLOCK), onClock, RISING);

  Serial.println("Ready");
}

void loop() {
  if (Serial.available() > 0) {
    char command = Serial.read();

    if (command >= '0' && command <= '9') {
      pulsesRemaining += (command == '0')?10: (command - '0');
    }else{
      switch (command) {
        case 'c':
          pulsesRemaining += 1;
          break;
        case 't':
          pulsesRemaining += 10;
          break;
        case 's':
          pulsesRemaining = 0;
          clkState = LOW;
          digitalWrite(CLK_STEP, LOW);
          break;
      }
    }
  }

  if (pulsesRemaining>0) {
    uint32_t currentMillis = millis();
    if (currentMillis - lastToggleTime >= PULSE_INTERVAL) {
      lastToggleTime = currentMillis; 
      clkState = !clkState;
      digitalWrite(CLK_STEP, clkState);
      if (clkState == LOW) {
        pulsesRemaining--;
      }
    }
  }
}
