import React, { useEffect } from "react";
import { Pressable } from "react-native";
import Animated, {
  Layout,
  useSharedValue,
  useAnimatedStyle,
  withTiming,
  withSequence,
  withDelay,
} from "react-native-reanimated";
import { Text } from "react-native";

export default function UserCard({
  rank,
  username,
  rating,
  highlight,
  movedUp,
  movedDown,
  onPress, // ✅ optional tap handler
}) {
  const flash = useSharedValue(0);

  // Flash when highlight updates
  useEffect(() => {
    if (highlight) {
      flash.value = withSequence(
        withTiming(1, { duration: 120 }),
        withDelay(120, withTiming(0, { duration: 400 }))
      );
    }
  }, [highlight]);

  const animatedStyle = useAnimatedStyle(() => {
    const bgColor = movedUp
      ? "#1b3d1b"
      : movedDown
      ? "#3d1b1b"
      : flash.value > 0
      ? "#333"
      : "#111";

    return {
      backgroundColor: withTiming(bgColor, { duration: 250 }),
    };
  });

  const CardContent = (
    <Animated.View
      layout={Layout.springify()}
      style={[
        {
          margin: 6,
          padding: 12,
          borderRadius: 12,
          borderColor: highlight ? "#FFD700" : "#333",
          borderWidth: 1.2,
        },
        animatedStyle,
      ]}
    >
      <Text style={{ color: "#FFD700", fontWeight: "bold", fontSize: 18 }}>
        #{rank}
      </Text>
      <Text style={{ color: "#fff", fontSize: 16 }}>{username}</Text>
      <Text style={{ color: "#888" }}>{rating}</Text>
    </Animated.View>
  );

  // ✅ Only make it pressable if `onPress` exists
  if (onPress) {
    return <Pressable onPress={onPress}>{CardContent}</Pressable>;
  }

  return CardContent;
}
