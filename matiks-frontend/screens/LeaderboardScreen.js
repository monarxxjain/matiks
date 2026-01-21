import React, { useEffect, useRef, useState } from "react";
import {
  FlatList,
  View,
  RefreshControl,
  TouchableOpacity,
  Animated,
  LayoutAnimation,
  UIManager,
  Platform,
} from "react-native";
import { ActivityIndicator, Appbar, Text } from "react-native-paper";
import axios from "axios";
import { MaterialIcons } from "@expo/vector-icons";
import UserCard from "../components/UserCard";

const API_BASE = process.env.EXPO_PUBLIC_API_BASE || "http://192.168.1.6:8080";
const WS_BASE = process.env.EXPO_PUBLIC_WS_BASE || "ws://192.168.1.6:8082/ws";

// Enable LayoutAnimation on Android
if (Platform.OS === "android" && UIManager.setLayoutAnimationEnabledExperimental) {
  UIManager.setLayoutAnimationEnabledExperimental(true);
}

export default function LeaderboardScreen() {
  const [users, setUsers] = useState([]);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [offset, setOffset] = useState(0);
  const [hasMore, setHasMore] = useState(true);
  const [fetchingMore, setFetchingMore] = useState(false);
  const [showScrollTop, setShowScrollTop] = useState(false);
  const flatListRef = useRef(null);
  const fadeAnim = useRef(new Animated.Value(0)).current;
  const limit = 100;

  // Fetch leaderboard data
  const fetchData = async (reset = false) => {
    if (reset) {
      setOffset(0);
      setUsers([]);
      setHasMore(true);
    }

    const currentOffset = reset ? 0 : offset;
    const url = `${API_BASE}/api/leaderboard?offset=${currentOffset}&limit=${limit}`;

    try {
      const res = await axios.get(url);
      const newUsers = res.data.users || [];
      if (reset) setUsers(newUsers);
      else setUsers((prev) => [...prev, ...newUsers]);

      if (newUsers.length < limit) setHasMore(false);
      setOffset(currentOffset + newUsers.length);
    } catch (e) {
      console.error("Leaderboard fetch error", e);
    } finally {
      setLoading(false);
      setRefreshing(false);
      setFetchingMore(false);
    }
  };

  const handleRefresh = () => {
    setRefreshing(true);
    fetchData(true);
  };

  const handleLoadMore = () => {
    if (!fetchingMore && hasMore) {
      setFetchingMore(true);
      fetchData(false);
    }
  };

  const scrollToTop = () => {
    flatListRef.current?.scrollToOffset({ offset: 0, animated: true });
  };

  const handleScroll = (event) => {
    const offsetY = event.nativeEvent.contentOffset.y;
    if (offsetY > 400 && !showScrollTop) {
      setShowScrollTop(true);
      Animated.timing(fadeAnim, {
        toValue: 1,
        duration: 300,
        useNativeDriver: true,
      }).start();
    } else if (offsetY <= 400 && showScrollTop) {
      setShowScrollTop(false);
      Animated.timing(fadeAnim, {
        toValue: 0,
        duration: 300,
        useNativeDriver: true,
      }).start();
    }
  };

  // WebSocket updates
  useEffect(() => {
    const ws = new WebSocket(WS_BASE);
    ws.onopen = () => console.log("✅ WebSocket connected");
    ws.onerror = (err) => console.error("WebSocket error:", err.message);
    ws.onclose = () => console.log("⚠️ WebSocket closed");

    ws.onmessage = (event) => {
      try {
        const delta = JSON.parse(event.data);
        setUsers((prev) => {
          const idx = prev.findIndex((u) => u.id === delta.user_id);
          if (idx === -1) return prev;

          const updated = [...prev];
          const oldRank = updated[idx].global_rank;

          updated[idx] = {
            ...updated[idx],
            rating: delta.rating,
            global_rank: delta.new_rank,
            justUpdated: true,
          };

          // Sort by rating descending
          updated.sort((a, b) => b.rating - a.rating);

          // Smoothly animate layout transitions
          LayoutAnimation.configureNext(LayoutAnimation.Presets.easeInEaseOut);

          // Reassign display ranks
          const reRanked = updated.map((u, i) => {
            const newRank = i + 1;
            const movedUp = u.id === delta.user_id && oldRank && oldRank > newRank;
            const movedDown = u.id === delta.user_id && oldRank && oldRank < newRank;
          
            return {
              ...u,
              display_rank: newRank,
              movedUp,
              movedDown,
            };
          });
          

          return reRanked;
        });
      } catch (e) {
        console.error("Failed to parse WebSocket message:", e);
      }
    };

    return () => ws.close();
  }, []);

  useEffect(() => {
    fetchData(true);
  }, []);

  if (loading)
    return (
      <View style={{ flex: 1, justifyContent: "center", alignItems: "center", backgroundColor: "#000" }}>
        <ActivityIndicator size="large" color="#FFD700" />
        <Text style={{ color: "#fff", marginTop: 10 }}>Loading leaderboard...</Text>
      </View>
    );

  return (
    <View style={{ flex: 1, backgroundColor: "#000" }}>
      <Appbar.Header style={{ backgroundColor: "#111" }}>
        <Appbar.Content title="Leaderboard" color="#FFD700" style={{paddingHorizontal: 10}} />
      </Appbar.Header>

      <FlatList
        ref={flatListRef}
        data={users}
        keyExtractor={(item) => item.id}
        refreshControl={<RefreshControl refreshing={refreshing} onRefresh={handleRefresh} />}
        onEndReached={handleLoadMore}
        onEndReachedThreshold={0.3}
        onScroll={handleScroll}
        style={{ padding: 8 }}
        renderItem={({ item, index }) => (
          <UserCard
            rank={item.display_rank}
            username={item.username}
            rating={item.rating}
            highlight={!item.movedUp && !item.movedDown && item.justUpdated}
            movedUp={item.movedUp}
            movedDown={item.movedDown}
          />
        )}
        ListFooterComponent={
          fetchingMore ? <ActivityIndicator color="#FFD700" style={{ marginVertical: 12 }} /> : null
        }
      />

      {showScrollTop && (
        <Animated.View
          style={{
            position: "absolute",
            bottom: 25,
            right: 20,
            opacity: fadeAnim,
          }}
        >
          <TouchableOpacity onPress={scrollToTop}>
            <View
              style={{
                backgroundColor: "#222",
                borderRadius: 30,
                padding: 10,
                elevation: 8,
              }}
            >
              <MaterialIcons name="arrow-upward" size={24} color="#FFD700" />
            </View>
          </TouchableOpacity>
        </Animated.View>
      )}
    </View>
  );
}
