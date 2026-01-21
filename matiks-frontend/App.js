import React from "react";
import { SafeAreaProvider } from "react-native-safe-area-context";
import { Provider as PaperProvider, MD3DarkTheme } from "react-native-paper";
import { NavigationContainer, DarkTheme } from "@react-navigation/native";
import { createMaterialBottomTabNavigator } from "@react-navigation/material-bottom-tabs";
import { MaterialCommunityIcons } from "@expo/vector-icons";
import "react-native-reanimated";
import LeaderboardScreen from "./screens/LeaderboardScreen";
import SearchScreen from "./screens/SearchScreen";
import UpdateRatingScreen from "./screens/UpdateRatingScreen";
import { SnackbarProvider } from "./context/SnackbarContext";

const Tab = createMaterialBottomTabNavigator();

export default function App() {
  return (
    <SafeAreaProvider>
      <PaperProvider theme={MD3DarkTheme}>
        <SnackbarProvider>
          <NavigationContainer theme={DarkTheme}>
            <Tab.Navigator
              shifting={true}
              activeColor="#FFD700"
              inactiveColor="#aaa"
              barStyle={{ backgroundColor: "#111" }}
            >
              <Tab.Screen
                name="Leaderboard"
                component={LeaderboardScreen}
                options={{
                  tabBarIcon: ({ color }) => (
                    <MaterialCommunityIcons
                      name="trophy"
                      color={color}
                      size={24}
                    />
                  ),
                }}
              />
              <Tab.Screen
                name="Search"
                component={SearchScreen}
                options={{
                  tabBarIcon: ({ color }) => (
                    <MaterialCommunityIcons
                      name="magnify"
                      color={color}
                      size={24}
                    />
                  ),
                }}
              />
              <Tab.Screen
                name="Update"
                component={UpdateRatingScreen}
                options={{
                  tabBarIcon: ({ color }) => (
                    <MaterialCommunityIcons
                      name="pencil"
                      color={color}
                      size={24}
                    />
                  ),
                }}
              />
            </Tab.Navigator>
          </NavigationContainer>
        </SnackbarProvider>
      </PaperProvider>
    </SafeAreaProvider>
  );
}
