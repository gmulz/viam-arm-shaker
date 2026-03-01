# Model grant-dev:arm-shaker:theta-shake-service

A generic service that makes a robot arm "shake" by rapidly oscillating a specified joint back and forth. The service takes a configured arm component and oscillates one of its joints by a specified angle (theta) for a specified number of repetitions. The arm returns to its initial position after shaking.

## Configuration
The following attribute template can be used to configure this model:

```json
{
  "arm": "<string>",
  "theta": <float>,
  "joint": <int>,
  "shakes": <int>,
  "extra_move_args": <object>
}
```

### Attributes

The following attributes are available for this model:

| Name              | Type   | Inclusion | Description                                                                                       |
|-------------------|--------|-----------|---------------------------------------------------------------------------------------------------|
| `arm`             | string | Required  | The name of the arm component to shake                                                            |
| `theta`           | float  | Optional  | The angle in degrees to oscillate the joint (default: 3 degrees)                                  |
| `joint`           | int    | Optional  | The index of the joint to shake (0-based, default: last joint in the arm)                         |
| `shakes`          | int    | Optional  | The number of oscillation cycles to perform (default: 20)                                         |
| `extra_move_args` | object | Optional  | Additional arguments to pass to the arm's MoveToJointPositions method (e.g., speed or smoothness) |

### Example Configuration

```json
{
  "arm": "my_arm",
  "theta": 5.0,
  "joint": 5,
  "shakes": 30,
  "extra_move_args": {
    "max_vel_degs_per_sec": 50
  }
}
```

## DoCommand

The service implements a single DoCommand to trigger the shaking behavior.

### shake_arm

Executes the arm shaking routine. The arm will oscillate the configured joint by the configured theta angle for the configured number of shakes, then return to its initial position.

```json
{
  "shake_arm": {}
}
```

**Response:** Returns `null` on success, or an error if the shake operation fails.

